package gui

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// selectedText returns the characters of each screen line that are drawn on the selection's background, with
// a line break that is selected as a space.
func selectedText(lines []string) []string {
	selected := make([]string, len(lines))
	for i, line := range lines {
		var b strings.Builder
		for _, c := range styledChars(line) {
			if c.bg == testSelectedBg {
				b.WriteString(c.char)
			}
		}
		selected[i] = b.String()
	}
	return selected
}

func TestEditSelectionIsDrawnOverWrapsAndLineBreaks(t *testing.T) {
	// Six columns of text after the numbers. The first line wraps after "abcdef", and the selection runs from
	// "d" through the line break of the second screen line, and on to "xy" of the next line.
	l := newTestEditLayout(missingDoc, testDoc("abcdefghij\nxyz\n"), inlineEditable, config.DiffLayoutInline, 12, 4, filediff.SideNew)
	caret := filediff.Caret{Cursor: at(1, 2), Anchor: at(0, 3), HasAnchor: true}
	lines := l.frame(0, l.height(), caret)
	assert.Equal(t, []string{"def", "ghij ", "xy", ""}, selectedText(lines))
}

func TestEditSelectionIsDrawnOnTheActiveSideOnly(t *testing.T) {
	l := newTestEditLayout(testDoc("abc\n"), testDoc("abd\n"), [2]bool{true, true}, config.DiffLayoutSideBySide, 30, 4, filediff.SideNew)
	// The selection runs from the start of the new side to the empty line after its break, so the break
	// is selected too.
	caret := filediff.Caret{Cursor: at(1, 0), Anchor: at(0, 0), HasAnchor: true}
	lines := l.frame(0, 1, caret)
	assert.Equal(t, "", selectedLeft(lines[0]), "the old side has no selection")
	assert.Equal(t, "abd ", selectedRight(lines[0]), "the new side's text and break are selected")
}

// selectedLeft returns the selected characters of the left column of a side-by-side screen line.
func selectedLeft(line string) string {
	left := strings.SplitN(line, "│", 2)[0]
	return strings.Join(selectedText([]string{left}), "")
}

// selectedRight returns the selected characters of the right column of a side-by-side screen line.
func selectedRight(line string) string {
	parts := strings.SplitN(line, "│", 2)
	return strings.Join(selectedText([]string{parts[1]}), "")
}

func TestEditChangedWordsAreDrawnInTheWordTint(t *testing.T) {
	l := newTestEditLayout(testDoc("alpha beta\n"), testDoc("alpha GAMMA\n"), [2]bool{true, true}, config.DiffLayoutInline, 40, 4, filediff.SideNew)
	added := l.drawer.bgs
	chars := styledChars(l.frame(0, l.height(), filediff.Caret{})[1])
	alpha := indexOfChar(chars, "a")
	assert.Equal(t, added.added, chars[alpha].bg, "an unchanged letter of a changed line has the line's tint")
	gamma := indexOfChar(chars, "G")
	assert.Equal(t, added.addedWord, chars[gamma].bg, "a changed word has the word's tint")
}

// indexOfChar returns the index of the first character that is char.
func indexOfChar(chars []styledChar, char string) int {
	for i, c := range chars {
		if c.char == char {
			return i
		}
	}
	return -1
}

// TestEscapeMemoFormatsTheSameAsTheFormatter checks the escapes that the memo takes from a probe against the
// formatter, for each style and token type of a random set of tokens.
func TestEscapeMemoFormatsTheSameAsTheFormatter(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	types := []chroma.TokenType{chroma.Text, chroma.Keyword, chroma.String, chroma.Comment, chroma.LineNumbers}
	styles := []*chroma.Style{forkFileHighlightStyle(false), forkFileHighlightStyle(true), plainStyle}
	for _, formatter := range []chroma.Formatter{formatters.Get("terminal256"), formatters.Get("terminal16m")} {
		memo := newEscapeMemo()
		for range 500 {
			token := chroma.Token{Type: types[rng.IntN(len(types))], Value: fmt.Sprintf("v%d 中", rng.IntN(1000))}
			style := styles[rng.IntN(len(styles))]
			assert.Equal(t, formatToken(formatter, style, token), memo.format(formatter, style, token), "%v", token)
		}
	}
}

// recordPattern matches the OSC 1717 record that a read view puts before each row.
var recordPattern = regexp.MustCompile(`\x1b\]1717;[^\x07]*\x07`)

// TestEditDrawsWhatTheReadViewsDraw checks the editor's rows against the read views' rows of the same files,
// with the records and the clear-to-end of the read views taken out. The editor's rows have no line of their own
// past the text, so each is compared to the read view's row as far as the text goes.
func TestEditDrawsWhatTheReadViewsDraw(t *testing.T) {
	oldContent := "package main\n\nfunc main() {\n\tprintln(\"hello\", 1)\n}\n"
	newContent := "package main\n\nfunc main() {\n\tprintln(\"hello, world\", 2)\n\treturn\n}\n"
	const width = 81
	opts := types.FileDiffOptions{
		Context:            -1,
		FoldFormat:         "⋯ %d unchanged lines",
		NoFinalNewlineNote: "[no eol]",
		CarriageReturnNote: "␍",
		TabWidth:           4,
		WrapLines:          true,
		ActiveSide:         sidePointer(filediff.SideNew),
	}
	// True colour, because chroma picks the 256-colour entry nearest to a colour from a map, so ties come out
	// differently from one run to the next; the comparison needs the same escapes every time.
	appearance := fileHighlightAppearance{lightBackground: false, trueColor: true}

	readRows := strings.Split(renderSideBySideFileDiff("main.go", oldContent, newContent, opts, appearance, types.ColumnWidthOf(width)), "\n")
	tabWidth := filediff.DisplayTabWidth(opts.TabWidth, filediff.NewDocument(oldContent).Lines, filediff.NewDocument(newContent).Lines)
	l := newTestEditLayoutIn(appearance, "main.go", testDoc(oldContent), testDoc(newContent), [2]bool{false, false}, config.DiffLayoutSideBySide, width, tabWidth, filediff.SideNew)
	// The read views tokenise each file whole, so the editor's tokens are the whole file's too.
	for s, content := range []string{oldContent, newContent} {
		l.sides[s].highlight.adopt(highlightWhole("main.go", filediff.NewDocument(content).Lines, 0))
	}
	editorRows := l.frame(0, l.height(), filediff.Caret{})
	assert.Len(t, editorRows, len(readRows))
	for i := range min(len(editorRows), len(readRows)) {
		want := recordPattern.ReplaceAllString(readRows[i], "")
		assert.Equal(t, want, editorRows[i], "screen line %d", i)
	}
}

// sidePointer returns a pointer to the side, as the view options take one.
func sidePointer(side filediff.Side) *filediff.Side {
	return &side
}

// TestEditDrawsInlineWhatTheReadViewDraws checks the inline rows against the read view's, character by
// character and colour by colour. The read view clears the rest of a row with its background; the editor pads
// it with spaces in the same background, so only the editor's padding may be longer.
func TestEditDrawsInlineWhatTheReadViewDraws(t *testing.T) {
	oldContent := "package main\n\nfunc main() {\n    println(\"hello\", 1)\n}\n"
	newContent := "package main\n\nfunc main() {\n    println(\"hello, world\", 2)\n    return\n}\n"
	opts := types.FileDiffOptions{
		Context:            -1,
		FoldFormat:         "⋯ %d unchanged lines",
		NoFinalNewlineNote: "[no eol]",
		CarriageReturnNote: "␍",
		TabWidth:           4,
		Layout:             config.DiffLayoutInline,
		ActiveSide:         sidePointer(filediff.SideNew),
	}
	appearance := fileHighlightAppearance{lightBackground: false, trueColor: true}

	readRows := strings.Split(renderInlineFileDiff("main.go", oldContent, newContent, opts, appearance), "\n")
	l := newTestEditLayoutIn(appearance, "main.go", testDoc(oldContent), testDoc(newContent), [2]bool{false, false}, config.DiffLayoutInline, 80, 4, filediff.SideNew)
	for s, content := range []string{oldContent, newContent} {
		l.sides[s].highlight.adopt(highlightWhole("main.go", filediff.NewDocument(content).Lines, 0))
	}
	editorRows := l.frame(0, l.height(), filediff.Caret{})
	assert.Len(t, editorRows, len(readRows))
	for i := range min(len(editorRows), len(readRows)) {
		want := styledChars(strings.ReplaceAll(recordPattern.ReplaceAllString(readRows[i], ""), clearToLineEnd, ""))
		got := styledChars(editorRows[i])
		if assert.GreaterOrEqual(t, len(got), len(want), "screen line %d", i) {
			assert.Equal(t, want, got[:len(want)], "screen line %d", i)
			for _, c := range got[len(want):] {
				assert.Equal(t, " ", c.char, "screen line %d: only padding follows the text", i)
			}
		}
	}
}

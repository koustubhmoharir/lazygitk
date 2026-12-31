package gui

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

const testFoldFormat = "⋯ %d unchanged lines"

// testDiffOptions returns the options of a test's diff, which show context lines around each
// change.
func testDiffOptions(context int) types.FileDiffOptions {
	return types.FileDiffOptions{
		Context:            context,
		FoldFormat:         testFoldFormat,
		NoFinalNewlineNote: "[no final newline]",
		CarriageReturnNote: "␍",
	}
}

var indexedAppearance = fileHighlightAppearance{lightBackground: false, trueColor: false}

// renderedView shows the rendered diff in a view, as the diff view does, so that the records
// and the visible text can be read back from it.
func renderedView(t *testing.T, rendered string) *gocui.View {
	t.Helper()
	v := gocui.NewView("diff", 0, 0, 400, 100, gocui.OutputNormal)
	_, err := v.Write([]byte(rendered))
	assert.NoError(t, err)
	return v
}

// recordsOf returns the OSC 1717 payload that each line of the view carries.
func recordsOf(v *gocui.View) []string {
	lines := v.DiffLineMetadata()
	records := make([]string, 0, len(lines))
	for _, metadata := range lines {
		records = append(records, strings.Join(metadata, " | "))
	}
	return records
}

// styledChar is one visible character of a row, with the foreground and background escapes
// in effect where it is drawn.
type styledChar struct {
	char, fg, bg string
}

// styledChars returns the visible characters of a row with their colours. A foreground or a
// background is the escape that set it, and a reset clears both.
func styledChars(row string) []styledChar {
	var chars []styledChar
	var fg, bg string
	for i := 0; i < len(row); {
		if row[i] == 0x1b {
			end := escapeSequenceEnd(row, i)
			seq := row[i:end]
			switch {
			case seq == "\x1b[0m":
				fg, bg = "", ""
			case strings.HasPrefix(seq, "\x1b[38;"):
				fg = seq
			case strings.HasPrefix(seq, "\x1b[48;"):
				bg = seq
			}
			i = end
			continue
		}
		r, size := utf8.DecodeRuneInString(row[i:])
		chars = append(chars, styledChar{char: string(r), fg: fg, bg: bg})
		i += size
	}
	return chars
}

// escapeSequenceEnd returns the index just past the escape sequence that starts at i. A
// control sequence ends at its final byte, and an OSC record at its BEL.
func escapeSequenceEnd(row string, i int) int {
	switch {
	case i+1 < len(row) && row[i+1] == '[':
		for j := i + 2; j < len(row); j++ {
			if row[j] >= 0x40 && row[j] <= 0x7e {
				return j + 1
			}
		}
	case i+1 < len(row) && row[i+1] == ']':
		if bel := strings.IndexByte(row[i:], 0x07); bel >= 0 {
			return i + bel + 1
		}
	}
	return len(row)
}

// backgroundOf returns the background of the first visible occurrence of text in row. It
// fails the test unless the text is in the row, and every character of it has that background.
func backgroundOf(t *testing.T, row string, text string) string {
	t.Helper()
	chars := styledChars(row)
	var visibleBuilder strings.Builder
	for _, c := range chars {
		visibleBuilder.WriteString(c.char)
	}
	visible := visibleBuilder.String()
	index := strings.Index(visible, text)
	if !assert.GreaterOrEqual(t, index, 0, "%q is not in the row %q", text, visible) {
		return ""
	}
	start := utf8.RuneCountInString(visible[:index])
	bg := chars[start].bg
	for _, c := range chars[start : start+utf8.RuneCountInString(text)] {
		assert.Equal(t, bg, c.bg, "background of %q in %q", c.char, text)
	}
	return bg
}

// The backgrounds of the tints, as their escapes: the dark and light tints in true colour, and
// the nearest entries of the 256-colour palette.
var (
	darkTrueColourBackgrounds = diffBackgrounds{
		removed:     "\x1b[48;2;74;18;24m",
		removedWord: "\x1b[48;2;110;30;40m",
		added:       "\x1b[48;2;10;48;12m",
		addedWord:   "\x1b[48;2;16;74;20m",
	}
	lightTrueColourBackgrounds = diffBackgrounds{
		removed:     "\x1b[48;2;251;223;228m",
		removedWord: "\x1b[48;2;245;191;202m",
		added:       "\x1b[48;2;226;244;220m",
		addedWord:   "\x1b[48;2;196;232;182m",
	}
	darkIndexedBackgrounds = diffBackgrounds{
		removed:     "\x1b[48;5;52m",
		removedWord: "\x1b[48;5;88m",
		added:       "\x1b[48;5;22m",
		addedWord:   "\x1b[48;5;28m",
	}
	lightIndexedBackgrounds = diffBackgrounds{
		removed:     "\x1b[48;5;224m",
		removedWord: "\x1b[48;5;217m",
		added:       "\x1b[48;5;194m",
		addedWord:   "\x1b[48;5;157m",
	}
)

func TestRenderInlineFileDiffShowsEachRowWithItsNumbersAndMarker(t *testing.T) {
	out := renderInlineFileDiff("f.txt", "one\ntwo\nthree\n", "one\n2\nthree\nfour\n", testDiffOptions(filediff.WholeFile), darkTrueColor)
	v := renderedView(t, out)

	assert.Equal(t, []string{
		"1 1   one",
		"2   - two",
		"  2 + 2",
		"3 3   three",
		"  4 + four",
	}, v.BufferLines())
	assert.Equal(t, []string{
		"1;c;1;;f.txt",
		"1;d;2;2;f.txt",
		"1;a;2;;f.txt",
		"1;c;3;;f.txt",
		"1;a;4;;f.txt",
	}, recordsOf(v))
}

func TestRenderInlineFileDiffStatesARemovedLineAsGitNumbersIt(t *testing.T) {
	// A removal is stated at the new-file line that follows it, whether or not a line was
	// added in its place. That is how git's diff with context lines numbers it.
	pure := renderInlineFileDiff("f.txt", "a\nb\nc\n", "a\nc\n", testDiffOptions(filediff.WholeFile), indexedAppearance)
	assert.Equal(t, []string{"1;c;1;;f.txt", "1;d;2;2;f.txt", "1;c;2;;f.txt"}, recordsOf(renderedView(t, pure)))

	replaced := renderInlineFileDiff("f.txt", "a\nb\nc\n", "a\nX\nc\n", testDiffOptions(filediff.WholeFile), indexedAppearance)
	assert.Equal(t, []string{"1;c;1;;f.txt", "1;d;2;2;f.txt", "1;a;2;;f.txt", "1;c;3;;f.txt"}, recordsOf(renderedView(t, replaced)))
}

func TestRenderInlineFileDiffOfADeletedFileShowsEveryLineRemoved(t *testing.T) {
	out := renderInlineFileDiff("f.txt", "a\nb\n", "", testDiffOptions(filediff.WholeFile), darkTrueColor)
	v := renderedView(t, out)

	assert.Equal(t, []string{"1   - a", "2   - b"}, v.BufferLines())
	assert.Equal(t, []string{"1;d;0;1;f.txt", "1;d;0;2;f.txt"}, recordsOf(v))
}

func TestRenderInlineFileDiffOfANewFileShowsEveryLineAdded(t *testing.T) {
	out := renderInlineFileDiff("f.txt", "", "x\ny\n", testDiffOptions(filediff.WholeFile), darkTrueColor)
	v := renderedView(t, out)

	assert.Equal(t, []string{"  1 + x", "  2 + y"}, v.BufferLines())
	assert.Equal(t, []string{"1;a;1;;f.txt", "1;a;2;;f.txt"}, recordsOf(v))
}

func TestRenderInlineFileDiffOfIdenticalContents(t *testing.T) {
	assert.Equal(t, "", renderInlineFileDiff("f.txt", "", "", testDiffOptions(filediff.WholeFile), darkTrueColor))

	// Shown with a few lines of context, nothing changed folds into one row. Its record is
	// the last line, as no line follows the fold.
	out := renderInlineFileDiff("f.txt", "a\nb\n", "a\nb\n", testDiffOptions(3), darkTrueColor)
	v := renderedView(t, out)
	assert.Equal(t, []string{"⋯ 2 unchanged lines"}, v.BufferLines())
	assert.Equal(t, []string{"1;h;2;;f.txt"}, recordsOf(v))
}

func TestRenderInlineFileDiffFoldsAllButTheContextNextToAChange(t *testing.T) {
	var lines []string
	for i := 1; i <= 12; i++ {
		lines = append(lines, "l"+strconv.Itoa(i))
	}
	newLines := append([]string{}, lines...)
	newLines[5] = "CHANGED"
	oldText := strings.Join(lines, "\n") + "\n"
	newText := strings.Join(newLines, "\n") + "\n"

	folded := renderedView(t, renderInlineFileDiff("f.txt", oldText, newText, testDiffOptions(1), indexedAppearance))
	assert.Equal(t, []string{
		"⋯ 4 unchanged lines",
		" 5  5   l5",
		" 6    - l6",
		"    6 + CHANGED",
		" 7  7   l7",
		"⋯ 5 unchanged lines",
	}, folded.BufferLines())
	assert.Equal(t, []string{
		"1;h;5;;f.txt",
		"1;c;5;;f.txt",
		"1;d;6;6;f.txt",
		"1;a;6;;f.txt",
		"1;c;7;;f.txt",
		"1;h;12;;f.txt",
	}, recordsOf(folded))

	whole := renderedView(t, renderInlineFileDiff("f.txt", oldText, newText, testDiffOptions(filediff.WholeFile), indexedAppearance))
	assert.Len(t, whole.BufferLines(), 13)
	assert.NotContains(t, strings.Join(whole.BufferLines(), "\n"), "⋯")
}

func TestRenderInlineFileDiffColoursAMultiLineCommentAsTheWholeFileDoes(t *testing.T) {
	// The comment opens above the fold, and its last line is the context of the change. That
	// line must be coloured as it is in the whole file, where the comment is known to be open.
	old := "/* open\nstill open\n*/\nvar x = 1\n"
	new := "/* open\nstill open\n*/\nvar x = 2\n"
	folded := renderInlineFileDiff("main.go", old, new, testDiffOptions(1), darkTrueColor)
	whole := renderInlineFileDiff("main.go", old, new, testDiffOptions(filediff.WholeFile), darkTrueColor)

	foldedRows := strings.Split(folded, "\n")
	wholeRows := strings.Split(whole, "\n")
	assert.Equal(t, wholeRows[2], foldedRows[1])
	assert.Contains(t, foldedRows[1], "\x1b[38;2;")
}

func TestRenderInlineFileDiffPairsALineThatDiffersOnlyInItsEnding(t *testing.T) {
	out := renderInlineFileDiff("f.txt", "a\nb\n", "a\r\nb\n", testDiffOptions(filediff.WholeFile), darkTrueColor)
	v := renderedView(t, out)

	assert.Equal(t, []string{"1   - a", "  1 + a ␍", "2 2   b"}, v.BufferLines())
	assert.Equal(t, []string{"1;d;1;1;f.txt", "1;a;1;;f.txt", "1;c;2;;f.txt"}, recordsOf(v))
}

func TestRenderInlineFileDiffNotesAFileWithoutAFinalNewline(t *testing.T) {
	changed := renderedView(t, renderInlineFileDiff("f.txt", "a\nb\n", "a\nb", testDiffOptions(filediff.WholeFile), indexedAppearance))
	assert.Equal(t, []string{"1 1   a", "2   - b", "  2 + b [no final newline]"}, changed.BufferLines())

	unchanged := renderedView(t, renderInlineFileDiff("f.txt", "a\nb", "a\nb", testDiffOptions(filediff.WholeFile), indexedAppearance))
	assert.Equal(t, []string{"1 1   a", "2 2   b [no final newline]"}, unchanged.BufferLines())
}

func TestRenderInlineFileDiffShowsControlCharactersInCaretNotation(t *testing.T) {
	// The ESC must not reach the view as a sequence: the text after it stays, as "^[".
	highlighted := renderedView(t, renderInlineFileDiff("main.go", "", "var s = \"a\x1b[31mb\"\n", testDiffOptions(filediff.WholeFile), darkTrueColor))
	assert.Equal(t, []string{"  1 + var s = \"a^[[31mb\""}, highlighted.BufferLines())

	plain := renderedView(t, renderInlineFileDiff("notes.unknownext", "", "x\x7f\ry\n", testDiffOptions(filediff.WholeFile), indexedAppearance))
	assert.Equal(t, []string{"  1 + x^?^My"}, plain.BufferLines())
}

func TestRenderInlineFileDiffTintsRemovedAndAddedRows(t *testing.T) {
	tests := []struct {
		name       string
		appearance fileHighlightAppearance
		want       diffBackgrounds
	}{
		{"dark true colour", darkTrueColor, darkTrueColourBackgrounds},
		{"light true colour", fileHighlightAppearance{lightBackground: true, trueColor: true}, lightTrueColourBackgrounds},
		{"dark 256 colours", indexedAppearance, darkIndexedBackgrounds},
		{"light 256 colours", fileHighlightAppearance{lightBackground: true}, lightIndexedBackgrounds},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := renderInlineFileDiff("notes.unknownext", "let x = one\nkeep\n", "let x = two\nkeep\n", testDiffOptions(filediff.WholeFile), test.appearance)
			rows := strings.Split(out, "\n")

			assert.Equal(t, test.want.removed, backgroundOf(t, rows[0], "- "))
			assert.Equal(t, test.want.removed, backgroundOf(t, rows[0], "let x = "))
			assert.Equal(t, test.want.removedWord, backgroundOf(t, rows[0], "one"))
			assert.Equal(t, test.want.added, backgroundOf(t, rows[1], "+ "))
			assert.Equal(t, test.want.addedWord, backgroundOf(t, rows[1], "two"))
			assert.Equal(t, "", backgroundOf(t, rows[2], "keep"))
		})
	}
}

func TestRenderInlineFileDiffDoesNotLeakATintIntoTheNextRow(t *testing.T) {
	out := renderInlineFileDiff("main.go", "package main\nfunc a() {}\nend\n", "package main\nfunc b() {}\nend\n", testDiffOptions(filediff.WholeFile), darkTrueColor)
	rows := strings.Split(out, "\n")

	for _, row := range rows {
		assert.True(t, strings.HasSuffix(row, clearToLineEnd+resetStyle), "row %q should end with the fill and a reset", row)
	}
	assert.Equal(t, "", backgroundOf(t, rows[0], "package"))
	assert.Equal(t, "", backgroundOf(t, rows[3], "end"))
}

func TestRenderInlineFileDiffShowsAnUnknownLanguageUncoloured(t *testing.T) {
	out := renderInlineFileDiff("notes.unknownext", "alpha\n", "beta\n", testDiffOptions(filediff.WholeFile), darkTrueColor)
	rows := strings.Split(out, "\n")

	assert.Equal(t, darkTrueColourBackgrounds.added, backgroundOf(t, rows[1], "beta"))
	chars := styledChars(rows[1])
	for _, c := range chars[len("  1 + "):] {
		assert.Equal(t, "", c.fg, "the text %q has no colour of its own", c.char)
	}
}

// A script that has no extension is coloured as the file that its interpreter names would be. The first line of the
// new side decides for both sides, and the old side's first line decides when the new side has no lines.
func TestRenderInlineFileDiffColoursAScriptByItsFirstLine(t *testing.T) {
	const script = "#!/bin/sh\necho \"$1\"\n"
	opts := testDiffOptions(filediff.WholeFile)
	for _, c := range []struct{ name, old, new string }{
		{"the new side's first line", "echo old\n", script},
		{"the new side's first line over the old", "#!/usr/bin/env python3\nprint(1)\n", script},
		{"the old side's first line when the new side is empty", script, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			// The rows name the file, so the shell script's rendering is taken with the script's name for the other.
			named := renderInlineFileDiff("deploy.sh", c.old, c.new, opts, darkTrueColor)
			assert.Contains(t, named, "\x1b[38;2;", "the script is coloured as a shell script is")
			assert.Equal(t, strings.ReplaceAll(named, "deploy.sh", "deploy"), renderInlineFileDiff("deploy", c.old, c.new, opts, darkTrueColor))
		})
	}
}

func TestRenderInlineFileDiffIgnoringWhitespaceShowsTheNewSideOfAMatchedLine(t *testing.T) {
	opts := testDiffOptions(filediff.WholeFile)
	opts.IgnoreWhitespace = true
	out := renderInlineFileDiff("f.go", "func f() {\n\treturn 1\n}\n", "func f() {\n    return 1\n}\nend\n", opts, indexedAppearance)
	v := renderedView(t, out)

	assert.Equal(t, []string{
		"1 1   func f() {",
		"2 2       return 1",
		"3 3   }",
		"  4 + end",
	}, v.BufferLines())
}

func TestRenderInlineFileDiffWithoutIgnoringWhitespaceShowsTheIndentationChange(t *testing.T) {
	out := renderInlineFileDiff("f.go", "a\n\tb\n", "a\n    b\n", testDiffOptions(filediff.WholeFile), indexedAppearance)
	lines := renderedView(t, out).BufferLines()

	// The indentation is a change: the old line is removed and the new one added.
	if assert.Len(t, lines, 3) {
		assert.Equal(t, "1 1   a", lines[0])
		assert.True(t, strings.HasPrefix(lines[1], "2   - "), lines[1])
		assert.True(t, strings.HasPrefix(lines[2], "  2 + "), lines[2])
	}
}

// Use the production renderer so geometry and output are always tested together.
func renderInlineFileDiff(path, oldContent, newContent string, opts types.FileDiffOptions, appearance fileHighlightAppearance) string {
	opts.Layout = config.DiffLayoutInline
	rows, _ := renderReview(path, newFilePair(oldContent, newContent), opts, appearance, 80, 0, testWork)
	return finalText(rows)
}

func renderSideBySideFileDiff(path, oldContent, newContent string, opts types.FileDiffOptions, appearance fileHighlightAppearance, colWidth int) string {
	opts.Layout = config.DiffLayoutSideBySide
	rows, _ := renderReview(path, newFilePair(oldContent, newContent), opts, appearance, colWidth*2+1, 0, testWork)
	return finalText(rows)
}

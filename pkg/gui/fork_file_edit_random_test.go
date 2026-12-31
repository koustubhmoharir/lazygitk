package gui

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
)

// randomPieces are the characters that random documents are made of: letters, spaces, tabs, control
// characters, wide characters, combining marks and a character that is wider than one column.
var randomPieces = []string{
	"a", "b", "Z", "_", " ", " ", "\t", "\t", "\x01", "\x7f", "\x1b", "中", "e\u0301", "é", "😀", "^", "x",
}

// randomDocument returns a random document, which may not exist, and may have a last line with no line
// break, lines with CRLF endings, and empty lines.
func randomDocument(rng *rand.Rand) filediff.Document {
	if rng.IntN(6) == 0 {
		return missingDoc
	}
	var content strings.Builder
	lines := rng.IntN(5)
	for i := range lines {
		for range rng.IntN(9) {
			content.WriteString(randomPieces[rng.IntN(len(randomPieces))])
		}
		if i < lines-1 || rng.IntN(3) > 0 {
			if rng.IntN(4) == 0 {
				content.WriteString("\r")
			}
			content.WriteString("\n")
		}
	}
	return filediff.NewDocument(content.String())
}

// positionsOf returns every position of a document's text, at each grapheme boundary of each line, and the
// empty line after the last line break. Each is found with uniseg, not with the editor's cells, so that the
// two are checked against each other.
func positionsOf(lines []filediff.Line) []filediff.Position {
	var positions []filediff.Position
	for i := range filediff.LineCount(lines) {
		text := ""
		if i < len(lines) {
			text = lines[i].Text
		}
		positions = append(positions, at(i, 0))
		for off := 0; off < len(text); {
			_, tail, _, _ := uniseg.FirstGraphemeClusterInString(text[off:], -1)
			off = len(text) - len(tail)
			positions = append(positions, at(i, off))
		}
	}
	return positions
}

// drawnCharacter returns the text that the document draws at a position: the character in caret notation,
// a tab's space, or a space for the end of a line and the empty line after the last break.
func drawnCharacter(lines []filediff.Line, p filediff.Position) string {
	text := ""
	if p.Line < len(lines) {
		text = lines[p.Line].Text
	}
	if p.Offset >= len(text) {
		return " "
	}
	cluster, _, _, _ := uniseg.FirstGraphemeClusterInString(text[p.Offset:], -1)
	if cluster == "\t" {
		return " "
	}
	return showControlCharacters(cluster)
}

// TestEditRandomPositionsRoundTripThroughTheScreen maps every position of random documents to a screen place
// in the frame, and back. The character drawn at the place is the document's character at the position, and
// a click on the place is the position again. The frame of each screen line equals that line of a full
// drawing.
func TestEditRandomPositionsRoundTripThroughTheScreen(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	paths := []string{"test.txt", "test.go"}
	for iteration := range 400 {
		oldDoc, newDoc := randomDocument(rng), randomDocument(rng)
		editable := [2]bool{rng.IntN(2) == 0, true}
		if rng.IntN(2) == 0 {
			editable = [2]bool{true, rng.IntN(2) == 0}
		}
		active := filediff.SideNew
		if editable[0] && (!editable[1] || rng.IntN(2) == 0) {
			active = filediff.SideOld
		}
		layout := config.DiffLayoutInline
		if rng.IntN(2) == 0 {
			layout = config.DiffLayoutSideBySide
		}
		// Every character must fit its column, or it is drawn as an ellipsis, which the round trip does not
		// test: the columns are at least as wide as the widest character and the number columns.
		width := 12 + rng.IntN(40)
		if layout == config.DiffLayoutSideBySide {
			width = 24 + rng.IntN(40)
		}
		tabWidth := 1 + rng.IntN(8)
		path := paths[rng.IntN(len(paths))]
		l := newTestEditLayoutOf(path, oldDoc, newDoc, editable, layout, width, tabWidth, active)
		activeLines := [2][]filediff.Line{oldDoc.Lines, newDoc.Lines}[active]
		full := l.frame(0, l.height(), filediff.Caret{})
		assert.Len(t, full, l.height(), "iteration %d", iteration)

		for _, p := range positionsOf(activeLines) {
			line, column, ok := l.caretAt(p)
			if !assert.True(t, ok, "iteration %d: %v has no place", iteration, p) {
				return
			}
			assert.Less(t, line, l.height())
			drawn := screenText(l.frame(line, 1, filediff.Caret{}))[0]
			rest, found := textFromColumn(drawn, column)
			want := drawnCharacter(activeLines, p)
			assert.True(t, found && strings.HasPrefix(rest, want),
				"iteration %d: at %v, drawn %q, want %q", iteration, p, drawn, want)

			side, back, ok := l.positionAt(line, column)
			assert.True(t, ok)
			assert.Equal(t, active, side, "iteration %d", iteration)
			assert.Equal(t, p, back, "iteration %d: round trip of %v", iteration, p)
		}

		top := rng.IntN(l.height() + 1)
		n := 1 + rng.IntN(l.height()+1)
		end := min(top+n, len(full))
		assert.True(t, slices.Equal(full[top:end], l.frame(top, n, filediff.Caret{})), "iteration %d: frame %d+%d", iteration, top, n)
	}
}

// TestEditFramesEqualTheFullDrawingForEachScreenLine draws a frame of every screen line of a long document with
// wrapped lines, and checks each one against the full drawing.
func TestEditFramesEqualTheFullDrawingForEachScreenLine(t *testing.T) {
	var content strings.Builder
	for i := range 30 {
		content.WriteString(strings.Repeat("word ", i%7+1) + "\t中文\n")
	}
	oldDoc := testDoc(content.String())
	newDoc := testDoc(strings.Replace(content.String(), "word", "WORD", 3))
	l := newTestEditLayout(oldDoc, newDoc, [2]bool{true, true}, config.DiffLayoutSideBySide, 30, 4, filediff.SideNew)
	caret := filediff.Caret{Cursor: at(4, 3), Anchor: at(2, 1), HasAnchor: true}
	full := l.frame(0, l.height(), caret)
	for line := range l.height() {
		assert.Equal(t, full[line:line+1], l.frame(line, 1, caret), "screen line %d", line)
	}
}

// TestEditEveryCursorPositionIsOnTheScreenWithBrokenBytes walks the text editor's cursor through text with
// bytes that are not UTF-8, next to characters that they could join. The editor and the layout must agree on
// where each character ends, or the cursor would have no place on the screen.
func TestEditEveryCursorPositionIsOnTheScreenWithBrokenBytes(t *testing.T) {
	content := "a\xff\u0301b\n\xe4\xb8x\xf0\x9f\n\U0001F468\u200d\xff\U0001F469\n\xff"
	doc := filediff.NewDocument(content)
	for _, layout := range []config.DiffLayout{config.DiffLayoutInline, config.DiffLayoutSideBySide} {
		l := newTestEditLayout(missingDoc, doc, [2]bool{false, true}, layout, 60, 4, filediff.SideNew)
		editor := filediff.NewTextEditor(filediff.NewBuffer(doc), 4)
		steps := 0
		for {
			p := editor.Caret().Cursor
			line, x, ok := l.caretAt(p)
			assert.True(t, ok, "position %v has no place", p)
			_, back, ok := l.positionAt(line, x)
			assert.True(t, ok)
			// The combining mark that has no letter takes no column, so its place is that of the next character.
			if p == at(0, 2) {
				p = at(0, 4)
			}
			assert.Equal(t, p, back)
			before := editor.Caret().Cursor
			editor.MoveRight(false)
			if editor.Caret().Cursor == before {
				break
			}
			steps++
		}
		assert.Greater(t, steps, 12)
	}
}

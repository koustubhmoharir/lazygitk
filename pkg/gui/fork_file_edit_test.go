package gui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/highlight"
	"github.com/rivo/uniseg"
)

// testSelectedBg is the background that selected text is drawn on in the 256-colour tests.
var testSelectedBg = indexedBackground(selectionEntryDark256)

// testEditorNotes are the notes the editor shows, as the interface gives them.
var testEditorNotes = diffNotes{noFinalNewline: "[no eol]", carriageReturn: "␍"}

// newTestEditLayout returns the layout of two documents, with the sides given as editable. The editable
// sides have their virtual line, as an editor gives them.
func newTestEditLayout(old, new filediff.Document, editable [2]bool, layout config.DiffLayout, width int, tabWidth int, active filediff.Side) *editLayout {
	return newTestEditLayoutOf("test.txt", old, new, editable, layout, width, tabWidth, active)
}

// newTestEditLayoutOf is newTestEditLayout for a file at the path, so that the lexer of the path is used.
func newTestEditLayoutOf(path string, old, new filediff.Document, editable [2]bool, layout config.DiffLayout, width int, tabWidth int, active filediff.Side) *editLayout {
	return newTestEditLayoutIn(indexedAppearance, path, old, new, editable, layout, width, tabWidth, active)
}

// newTestEditLayoutIn is newTestEditLayoutOf in the given appearance of the terminal.
func newTestEditLayoutIn(appearance fileHighlightAppearance, path string, old, new filediff.Document, editable [2]bool, layout config.DiffLayout, width int, tabWidth int, active filediff.Side) *editLayout {
	docs := [2]filediff.Document{old, new}
	var sides [2]editSide
	for s, doc := range docs {
		sides[s] = editSide{
			lines:     doc.Lines,
			virtual:   editable[s] && filediff.LineCount(doc.Lines) > len(doc.Lines),
			highlight: newEditHighlight(highlight.ForFile(path, "", nil), doc.Lines, appearance),
		}
	}
	return newEditLayout(editLayoutInput{
		sides:      sides,
		blocks:     filediff.LineMatcher{}.Match(old.Lines, new.Lines),
		layout:     layout,
		width:      width,
		tabWidth:   tabWidth,
		active:     active,
		notes:      testEditorNotes,
		appearance: appearance,
	})
}

// screenText returns the screen lines of a frame as plain text, with the escapes removed.
func screenText(lines []string) []string {
	text := make([]string, len(lines))
	for i, line := range lines {
		text[i] = stripAnsi(line)
	}
	return text
}

// textFromColumn returns the text of a screen line from the column x on, where a character starts, or
// false when no character starts there.
func textFromColumn(line string, x int) (string, bool) {
	column := 0
	for rest := line; rest != ""; {
		_, tail, width, _ := uniseg.FirstGraphemeClusterInString(rest, -1)
		// A character that takes no column is not what is drawn there.
		if column == x && width > 0 {
			return rest, true
		}
		column += width
		rest = tail
	}
	return "", false
}

// at returns the position at a line and an offset, for shorter tests.
func at(line, offset int) filediff.Position {
	return filediff.Position{Line: line, Offset: offset}
}

// testDoc returns the document of the content.
func testDoc(content string) filediff.Document {
	return filediff.NewDocument(content)
}

package filediff

import "strings"

// defaultTabWidth is the width of a tab in columns, until the session is given another.
const defaultTabWidth = 4

// changeKind is the kind of the last change that an editor made. A change of the same kind as the
// one before it joins that step in the undo history, when nothing else came between them.
type changeKind int

const (
	// changeOther is a change that always makes a step of its own: a paste, cut, indent, new line,
	// word deletion, or a change made elsewhere.
	changeOther changeKind = iota
	changeTyping
	changeBackspace
	changeDelete
)

// TextEditor edits one side's text: it moves a cursor and a selection through the Buffer's document,
// and makes changes to it. Its rules are those of a text prompt, extended to lines: a line break is
// a cell of its own, and a cursor can sit after the last line break. The positions it keeps are
// always on grapheme boundaries, and the columns it keeps count tabs and wide characters.
type TextEditor struct {
	buffer   *Buffer
	tabWidth int
	caret    Caret
	// wantColumn is the display column that up and down keep, so that moving through short lines
	// does not lose the column the cursor was in.
	wantColumn int
	kind       changeKind
}

// NewTextEditor returns an editor of the buffer's text, with the cursor at the start. Tabs are
// tabWidth columns wide.
func NewTextEditor(buffer *Buffer, tabWidth int) *TextEditor {
	return &TextEditor{buffer: buffer, tabWidth: max(tabWidth, 1)}
}

// lines returns the lines of the text being edited.
func (e *TextEditor) lines() []Line {
	return e.buffer.Document().Lines
}

// Caret returns the cursor and the selection's anchor.
func (e *TextEditor) Caret() Caret {
	return e.caret
}

// Selected reports whether any text is selected.
func (e *TextEditor) Selected() bool {
	_, _, ok := e.caret.Range()
	return ok
}

// SelectedText returns the selected text, with its line breaks as "\n". It is empty when nothing is
// selected.
func (e *TextEditor) SelectedText() string {
	start, end, ok := e.caret.Range()
	if !ok {
		return ""
	}
	lines := e.lines()
	var text strings.Builder
	for i := start.Line; i <= end.Line; i++ {
		line := lineAt(lines, i).Text
		from, to := 0, len(line)
		if i == start.Line {
			from = start.Offset
		}
		if i == end.Line {
			to = end.Offset
		}
		text.WriteString(line[from:to])
		if i < end.Line {
			text.WriteByte('\n')
		}
	}
	return text.String()
}

// resync brings the caret into the document after the document changed without the editor, by a
// take of rows or an undo of one. It drops the selection, since the text it marked may be gone, and
// the cursor goes to the nearest place in the new text.
func (e *TextEditor) resync() {
	e.caret = Caret{Cursor: ClampPosition(e.lines(), e.caret.Cursor)}
	e.wantColumn = e.columnOf(e.caret.Cursor)
	e.kind = changeOther
}

// columnOf returns the display column of a position in the text.
func (e *TextEditor) columnOf(p Position) int {
	return columnAt(lineAt(e.lines(), p.Line).Text, p.Offset, e.tabWidth)
}

// moveTo puts the cursor at p. Extending the selection keeps its anchor, or starts one at the old
// cursor. Not extending drops the selection. The cursor's column becomes the one that up and down
// keep. A move ends the step that typing was in.
func (e *TextEditor) moveTo(p Position, extend bool) {
	e.caret = e.caret.withCursor(p, extend)
	e.wantColumn = e.columnOf(p)
	e.kind = changeOther
}

// withCursor returns the caret with the cursor at p, extending the selection from the old cursor when
// asked to, and dropping it otherwise.
func (c Caret) withCursor(p Position, extend bool) Caret {
	if !extend {
		return Caret{Cursor: p}
	}
	anchor := c.Anchor
	if !c.HasAnchor {
		anchor = c.Cursor
	}
	return Caret{Cursor: p, Anchor: anchor, HasAnchor: true}
}

package filediff

import (
	"slices"
	"strings"
)

// Type inserts typed text at the cursor, or in place of the selection. Typed characters in a row
// make one undo step, which a word that starts after whitespace ends, so that undoing a run of
// typing takes back a word at a time.
func (e *TextEditor) Type(text string) bool {
	joins := !e.Selected() && !e.startsWordAfterSpace(text)
	return e.replaceSelection(text, changeTyping, joins)
}

// startsWordAfterSpace reports whether text begins a word, a character that is not whitespace, and the
// cell before the cursor is whitespace.
func (e *TextEditor) startsWordAfterSpace(text string) bool {
	_, before, ok := cellBefore(e.lines(), e.caret.Cursor)
	if !ok || !isWhitespace(before) || text == "" {
		return false
	}
	return !isWhitespace(text[:clusterEnd(text, 0)])
}

// Paste inserts pasted text at the cursor, or in place of the selection. Any of "\n", "\r\n" and "\r"
// is a line break in it. It is a step of its own.
func (e *TextEditor) Paste(text string) bool {
	return e.replaceSelection(text, changeOther, false)
}

// NewLine breaks the line at the cursor, or replaces the selection with a break. The new line starts
// with the leading whitespace of the line, up to the cursor.
func (e *TextEditor) NewLine() bool {
	start, end, _ := e.caret.Range()
	text := lineAt(e.lines(), start.Line).Text
	indent := leadingWhitespace(text)
	indent = indent[:min(len(indent), start.Offset)]
	return e.change(start, end, "\n"+indent, changeOther, false)
}

// Backspace deletes the selection, or else the cell before the cursor: a character, or the line break
// before it, which joins the two lines.
func (e *TextEditor) Backspace() bool {
	start, end, selected := e.caret.Range()
	if !selected {
		before, _, ok := cellBefore(e.lines(), e.caret.Cursor)
		if !ok {
			return false
		}
		start = before
	}
	return e.change(start, end, "", changeBackspace, !selected)
}

// Delete deletes the selection, or else the cell after the cursor: a character, or the line break
// after it, which joins the next line to this one.
func (e *TextEditor) Delete() bool {
	start, end, selected := e.caret.Range()
	if !selected {
		after, _, ok := cellAfter(e.lines(), e.caret.Cursor)
		if !ok {
			return false
		}
		end = after
	}
	return e.change(start, end, "", changeDelete, !selected)
}

// DeleteWordLeft deletes the selection, or else the word before the cursor, as a prompt does. It is a
// step of its own.
func (e *TextEditor) DeleteWordLeft() bool {
	start, end, selected := e.caret.Range()
	if !selected {
		start = wordLeft(e.lines(), e.caret.Cursor)
	}
	return e.change(start, end, "", changeOther, false)
}

// DeleteWordRight deletes the selection, or else the word after the cursor, as a prompt does. It is a
// step of its own.
func (e *TextEditor) DeleteWordRight() bool {
	start, end, selected := e.caret.Range()
	if !selected {
		end = wordRight(e.lines(), e.caret.Cursor)
	}
	return e.change(start, end, "", changeOther, false)
}

// Cut deletes the selected text, which the caller may have copied with SelectedText first. It reports
// false when nothing is selected.
func (e *TextEditor) Cut() bool {
	start, end, selected := e.caret.Range()
	return selected && e.change(start, end, "", changeOther, false)
}

// Undo takes back the last change, and puts the cursor and selection back as they were before it. It
// reports false when there is nothing to undo.
func (e *TextEditor) Undo() bool {
	r, ok := e.buffer.UndoStep()
	if ok {
		e.restore(r)
	}
	return ok
}

// Redo makes the last undone change again, and puts the cursor and selection back as they were after
// it. It reports false when there is nothing to redo.
func (e *TextEditor) Redo() bool {
	r, ok := e.buffer.RedoStep()
	if ok {
		e.restore(r)
	}
	return ok
}

// restore puts the cursor where an undo or redo left it. A change made without an editor has no
// cursor to restore, so the cursor goes to its line, the start of it.
func (e *TextEditor) restore(r Restored) {
	e.caret = Caret{Cursor: Position{Line: r.Line}}
	if r.HasState {
		e.caret = r.State
	}
	e.caret.Cursor = ClampPosition(e.lines(), e.caret.Cursor)
	e.wantColumn = e.columnOf(e.caret.Cursor)
	e.kind = changeOther
}

// replaceSelection replaces the selection, or inserts at the cursor when nothing is selected.
func (e *TextEditor) replaceSelection(text string, kind changeKind, joins bool) bool {
	start, end, _ := e.caret.Range()
	return e.change(start, end, text, kind, joins)
}

// change replaces the text from start to end with text, as one edit. The cursor goes after the new
// text, and the selection is dropped. Joins says the edit may join the last step, which is only the
// case when the editor's last change was of the same kind. It reports whether the text changed.
func (e *TextEditor) change(start, end Position, text string, kind changeKind, joins bool) bool {
	edit, cursor, changed := replaceSpan(e.buffer.Document(), start, end, text)
	before := e.caret
	after := Caret{Cursor: cursor}
	if !changed {
		// Replacing text with the same text still moves the cursor past it and drops the selection.
		e.caret = after
		e.wantColumn = e.columnOf(cursor)
		return false
	}
	e.buffer.ApplyEditing(edit, before, after, joins && e.kind == kind)
	// The column is measured in the new text, so the edit is applied first.
	e.caret = after
	e.wantColumn = e.columnOf(cursor)
	e.kind = kind
	return true
}

// replaceSpan returns the edit that replaces the text from start to end with text, and the cursor
// after the new text. The edit is one replacement of the lines from start's line to end's line. It
// reports false when the document would not change.
func replaceSpan(doc Document, start, end Position, text string) (Edit, Position, bool) {
	if start == end && text == "" {
		return Edit{}, start, false
	}
	lines := doc.Lines
	first := start.Line
	removedEnd := min(end.Line+1, len(lines))
	var removed []Line
	if removedEnd > first {
		removed = slices.Clone(lines[first:removedEnd])
	}
	prefix := lineAt(lines, first).Text[:start.Offset]
	last := lineAt(lines, end.Line)
	suffix := last.Text[end.Offset:]

	pieces := splitLineBreaks(text)
	var added []Line
	var cursor Position
	if len(pieces) == 1 {
		line := canonical(Line{Text: prefix + text + suffix, Ending: last.Ending})
		added = []Line{line}
		cursor = Position{Line: first, Offset: snapForward(line.Text, len(prefix)+len(text))}
	} else {
		ending := breakEnding(lines, first)
		added = append(added, canonical(Line{Text: prefix + pieces[0], Ending: ending}))
		for _, piece := range pieces[1 : len(pieces)-1] {
			added = append(added, Line{Text: piece, Ending: ending})
		}
		tail := pieces[len(pieces)-1]
		added = append(added, Line{Text: tail + suffix, Ending: last.Ending})
		cursor = Position{Line: first + len(pieces) - 1, Offset: snapForward(tail+suffix, len(tail))}
	}
	// A last line with no text and no ending is the empty line after the last break, which is not
	// stored. It only appears when the edit ends the document, and the cursor then goes to it.
	if n := len(added); n > 0 && added[n-1] == (Line{}) {
		added = added[:n-1]
	}

	exists := doc.Exists || text != ""
	if exists == doc.Exists && slices.Equal(removed, added) {
		return Edit{}, cursor, false
	}
	edit := Edit{
		Replacements: []Replacement{{Start: first, Removed: removed, Added: added}},
		ExistsBefore: doc.Exists,
		ExistsAfter:  exists,
	}
	return edit, cursor, true
}

// splitLineBreaks splits text at each of its line breaks, "\r\n", "\n" or "\r", and returns the
// pieces between them. Text with no breaks is one piece.
func splitLineBreaks(text string) []string {
	var pieces []string
	start := 0
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '\r':
			pieces = append(pieces, text[start:i])
			if i+1 < len(text) && text[i+1] == '\n' {
				i++
			}
			start = i + 1
		case '\n':
			pieces = append(pieces, text[start:i])
			start = i + 1
		}
	}
	return append(pieces, text[start:])
}

// canonical returns the line as splitting its content gives it. A "\r" just before a "\n" is part of
// the ending, so a line that would end in "\r" and then "\n" takes "\r\n" as its ending. The bytes
// are the same either way; the line is only kept in the form that a split of the file gives.
func canonical(line Line) Line {
	if line.Ending == "\n" && strings.HasSuffix(line.Text, "\r") {
		return Line{Text: line.Text[:len(line.Text)-1], Ending: "\r\n"}
	}
	return line
}

// breakEnding returns the ending for a new line break made in the line at index i. That is the line's
// own ending, or the file's most common ending when the line has none.
func breakEnding(lines []Line, i int) string {
	if ending := lineAt(lines, i).Ending; ending != "" {
		return ending
	}
	return commonEnding(lines)
}

// commonEnding returns the most common line ending of the lines, "\r\n" or "\n". A file with no
// endings, or with as many of each, gets "\n".
func commonEnding(lines []Line) string {
	crlf, lf := 0, 0
	for _, line := range lines {
		switch line.Ending {
		case "\r\n":
			crlf++
		case "\n":
			lf++
		}
	}
	if crlf > lf {
		return "\r\n"
	}
	return "\n"
}

// leadingWhitespace returns the spaces and tabs that the text starts with.
func leadingWhitespace(text string) string {
	return text[:len(text)-len(strings.TrimLeft(text, whitespaces))]
}

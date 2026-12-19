package filediff

// MoveLeft moves the cursor one cell left, across a line break to the end of the line before. With
// a selection and not extending, it goes to the selection's start instead.
func (e *TextEditor) MoveLeft(extend bool) {
	if start, _, ok := e.caret.Range(); ok && !extend {
		e.moveTo(start, false)
		return
	}
	before, _, ok := cellBefore(e.lines(), e.caret.Cursor)
	if !ok {
		before = e.caret.Cursor
	}
	e.moveTo(before, extend)
}

// MoveRight moves the cursor one cell right, across a line break to the start of the next line.
// With a selection and not extending, it goes to the selection's end instead.
func (e *TextEditor) MoveRight(extend bool) {
	if _, end, ok := e.caret.Range(); ok && !extend {
		e.moveTo(end, false)
		return
	}
	after, _, ok := cellAfter(e.lines(), e.caret.Cursor)
	if !ok {
		after = e.caret.Cursor
	}
	e.moveTo(after, extend)
}

// MoveWordLeft moves the cursor to the start of the word before it, as a prompt does.
func (e *TextEditor) MoveWordLeft(extend bool) {
	e.moveTo(wordLeft(e.lines(), e.caret.Cursor), extend)
}

// MoveWordRight moves the cursor to the end of the word after it, as a prompt does.
func (e *TextEditor) MoveWordRight(extend bool) {
	e.moveTo(wordRight(e.lines(), e.caret.Cursor), extend)
}

// MoveLines moves the cursor by count lines, up for a negative count, and keeps the column it
// was in, so that a short line does not change the column for the lines after it. A line that is
// shorter than the column puts the cursor at its end.
func (e *TextEditor) MoveLines(count int, extend bool) {
	lines := e.lines()
	line := min(max(e.caret.Cursor.Line+count, 0), LineCount(lines)-1)
	offset := offsetAtColumn(lineAt(lines, line).Text, e.wantColumn, e.tabWidth)
	want := e.wantColumn
	e.caret = e.caret.withCursor(Position{Line: line, Offset: offset}, extend)
	e.wantColumn = want
	e.kind = changeOther
}

// MoveLineStart moves the cursor to the first non-blank character of its line. Pressed again there,
// it goes to the start of the line, and at the start it goes to the first non-blank character.
func (e *TextEditor) MoveLineStart(extend bool) {
	text := lineAt(e.lines(), e.caret.Cursor.Line).Text
	first := firstNonBlank(text)
	target := first
	if e.caret.Cursor.Offset == first {
		target = 0
	}
	e.moveTo(Position{Line: e.caret.Cursor.Line, Offset: target}, extend)
}

// MoveLineEnd moves the cursor to the end of its line, before the line break.
func (e *TextEditor) MoveLineEnd(extend bool) {
	text := lineAt(e.lines(), e.caret.Cursor.Line).Text
	e.moveTo(Position{Line: e.caret.Cursor.Line, Offset: len(text)}, extend)
}

// MoveDocumentStart moves the cursor to the start of the first line.
func (e *TextEditor) MoveDocumentStart(extend bool) {
	e.moveTo(Position{}, extend)
}

// MoveDocumentEnd moves the cursor to the end of the document, which is after its last line break
// when the last line has one.
func (e *TextEditor) MoveDocumentEnd(extend bool) {
	e.moveTo(documentEnd(e.lines()), extend)
}

// MoveTo puts the cursor at p, brought to the nearest valid position, as a click in the text does.
func (e *TextEditor) MoveTo(p Position, extend bool) {
	e.moveTo(ClampPosition(e.lines(), p), extend)
}

// PositionAtColumn returns the position at a display column of a line, brought into the text as
// MoveLines does it. It maps a click to a position for MoveTo.
func (e *TextEditor) PositionAtColumn(line int, column int) Position {
	lines := e.lines()
	line = min(max(line, 0), LineCount(lines)-1)
	return Position{Line: line, Offset: offsetAtColumn(lineAt(lines, line).Text, column, e.tabWidth)}
}

// SelectAll selects the whole text, with the cursor at its end.
func (e *TextEditor) SelectAll() {
	e.caret = Caret{Cursor: documentEnd(e.lines()), Anchor: Position{}, HasAnchor: true}
	e.wantColumn = e.columnOf(e.caret.Cursor)
	e.kind = changeOther
}

// documentEnd returns the position after the last character of the lines, which is the empty line
// after the last line break when there is one.
func documentEnd(lines []Line) Position {
	last := LineCount(lines) - 1
	return Position{Line: last, Offset: len(lineAt(lines, last).Text)}
}

// firstNonBlank returns the offset of the first character of the text that is not a space or a tab,
// or the end of the text when there is none.
func firstNonBlank(text string) int {
	for off := 0; off < len(text); {
		end := ClusterEnd(text, off)
		if !inSet(whitespaces, text[off:end]) {
			return off
		}
		off = end
	}
	return len(text)
}

// SelectWordAt selects the word that the position is in, as a double click does, with the cursor at its
// end. A position on a space or a separator selects nothing, and only moves the cursor there.
func (e *TextEditor) SelectWordAt(p Position) {
	lines := e.lines()
	if _, cell, ok := cellAfter(lines, p); !ok || !isWordCell(cell) {
		e.moveTo(p, false)
		return
	}
	end := wordRight(lines, p)
	start := wordLeft(lines, end)
	e.caret = Caret{Cursor: end, Anchor: start, HasAnchor: true}
	e.wantColumn = e.columnOf(end)
	e.kind = changeOther
}

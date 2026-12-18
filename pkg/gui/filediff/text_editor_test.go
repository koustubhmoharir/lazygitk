package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// editorOn returns an editor of the content, with the cursor at the start.
func editorOn(content string) *TextEditor {
	return NewTextEditor(NewBuffer(NewDocument(content)), 4)
}

// placed returns an editor of the content, with the cursor at p.
func placed(content string, p Position) *TextEditor {
	e := editorOn(content)
	e.MoveTo(p, false)
	return e
}

// at returns the position at a line and a byte offset.
func at(line int, offset int) Position {
	return Position{Line: line, Offset: offset}
}

// textOf returns the content of the editor's text, with its line endings.
func textOf(e *TextEditor) string {
	return e.buffer.Document().Content()
}

func TestMoves(t *testing.T) {
	tests := []struct {
		name    string
		content string
		start   Position
		move    func(*TextEditor)
		want    Position
	}{
		{name: "right across an LF break", content: "ab\ncd", start: at(0, 2), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(1, 0)},
		{name: "right across a CRLF break", content: "ab\r\ncd", start: at(0, 2), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(1, 0)},
		{name: "right at the end without a final newline stays", content: "ab", start: at(0, 2), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(0, 2)},
		{name: "right at the end of a final newline goes to the empty line", content: "ab\n", start: at(0, 2), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(1, 0)},
		{name: "right on the empty line after the final newline stays", content: "ab\n", start: at(1, 0), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(1, 0)},
		{name: "right over a wide character", content: "中a", start: at(0, 0), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(0, 3)},
		{name: "right over a letter and its combining mark", content: "e\u0301x", start: at(0, 0), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(0, 3)},
		{name: "right over a family emoji", content: "👨\u200d👩\u200d👧x", start: at(0, 0), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(0, 18)},
		{name: "right over an invalid byte is one step", content: "\xffa", start: at(0, 0), move: func(e *TextEditor) { e.MoveRight(false) }, want: at(0, 1)},
		{name: "left across an LF break", content: "ab\ncd", start: at(1, 0), move: func(e *TextEditor) { e.MoveLeft(false) }, want: at(0, 2)},
		{name: "left across a CRLF break", content: "ab\r\ncd", start: at(1, 0), move: func(e *TextEditor) { e.MoveLeft(false) }, want: at(0, 2)},
		{name: "left at the start stays", content: "ab", start: at(0, 0), move: func(e *TextEditor) { e.MoveLeft(false) }, want: at(0, 0)},
		{name: "left over a letter and its combining mark", content: "xe\u0301", start: at(0, 4), move: func(e *TextEditor) { e.MoveLeft(false) }, want: at(0, 1)},
		{name: "left over an invalid byte", content: "a\xff", start: at(0, 2), move: func(e *TextEditor) { e.MoveLeft(false) }, want: at(0, 1)},
		{name: "word right ends a word", content: "foo bar.baz", start: at(0, 0), move: func(e *TextEditor) { e.MoveWordRight(false) }, want: at(0, 3)},
		{name: "word right skips spaces then a word", content: "foo bar.baz", start: at(0, 3), move: func(e *TextEditor) { e.MoveWordRight(false) }, want: at(0, 7)},
		{name: "word right over a separator run", content: "bar.baz", start: at(0, 3), move: func(e *TextEditor) { e.MoveWordRight(false) }, want: at(0, 4)},
		{name: "word right at a line end goes to the next line", content: "ab\ncd", start: at(0, 2), move: func(e *TextEditor) { e.MoveWordRight(false) }, want: at(1, 0)},
		{name: "word left starts a word", content: "foo bar", start: at(0, 7), move: func(e *TextEditor) { e.MoveWordLeft(false) }, want: at(0, 4)},
		{name: "word left from the start of a word goes to the one before", content: "foo bar", start: at(0, 4), move: func(e *TextEditor) { e.MoveWordLeft(false) }, want: at(0, 0)},
		{name: "word left from a line start goes to the line end before", content: "ab\r\ncd", start: at(1, 0), move: func(e *TextEditor) { e.MoveWordLeft(false) }, want: at(0, 2)},
		{name: "line start goes to the first non-blank", content: "  x", start: at(0, 2+1), move: func(e *TextEditor) { e.MoveLineStart(false) }, want: at(0, 2)},
		{name: "line start again goes to column zero", content: "  x", start: at(0, 2), move: func(e *TextEditor) { e.MoveLineStart(false) }, want: at(0, 0)},
		{name: "line start at column zero goes to the first non-blank", content: "  x", start: at(0, 0), move: func(e *TextEditor) { e.MoveLineStart(false) }, want: at(0, 2)},
		{name: "line start of a blank line", content: "   \nx", start: at(0, 1), move: func(e *TextEditor) { e.MoveLineStart(false) }, want: at(0, 3)},
		{name: "line end is before the break", content: "ab\r\ncd", start: at(0, 0), move: func(e *TextEditor) { e.MoveLineEnd(false) }, want: at(0, 2)},
		{name: "document start", content: "ab\ncd", start: at(1, 1), move: func(e *TextEditor) { e.MoveDocumentStart(false) }, want: at(0, 0)},
		{name: "document end without a final newline", content: "ab\ncd", start: at(0, 0), move: func(e *TextEditor) { e.MoveDocumentEnd(false) }, want: at(1, 2)},
		{name: "document end with a final newline is the empty line", content: "ab\r\ncd\r\n", start: at(0, 0), move: func(e *TextEditor) { e.MoveDocumentEnd(false) }, want: at(2, 0)},
		{name: "document end of no lines", content: "", start: at(0, 0), move: func(e *TextEditor) { e.MoveDocumentEnd(false) }, want: at(0, 0)},
		{name: "down keeps the column through a short line", content: "abcdef\nx\nabcdef", start: at(0, 4), move: func(e *TextEditor) { e.MoveLines(1, false) }, want: at(1, 1)},
		{name: "down again returns to the column", content: "abcdef\nx\nabcdef", start: at(1, 1), move: func(e *TextEditor) { e.MoveLines(1, false) }, want: at(2, 1)},
		{name: "down by pages keeps the column", content: "abcdef\nx\nabcdef", start: at(0, 4), move: func(e *TextEditor) { e.MoveLines(2, false) }, want: at(2, 4)},
		{name: "up past the first line goes to the start", content: "ab\ncd", start: at(1, 1), move: func(e *TextEditor) { e.MoveLines(-5, false) }, want: at(0, 1)},
		{name: "down to the empty line after a final newline", content: "ab\n", start: at(0, 2), move: func(e *TextEditor) { e.MoveLines(1, false) }, want: at(1, 0)},
		{name: "down keeps a tab's column", content: "\tab\nabcdef", start: at(0, 1), move: func(e *TextEditor) { e.MoveLines(1, false) }, want: at(1, 4)},
		{name: "down keeps a wide character's column", content: "中中\nabcd", start: at(0, 3), move: func(e *TextEditor) { e.MoveLines(1, false) }, want: at(1, 2)},
		{name: "a click goes to the position, clamped", content: "ab\ncd", start: at(0, 0), move: func(e *TextEditor) { e.MoveTo(at(0, 99), false) }, want: at(0, 2)},
		{name: "a click past the last line goes to the last line, column kept", content: "ab\ncd", start: at(0, 0), move: func(e *TextEditor) { e.MoveTo(at(5, 1), false) }, want: at(1, 1)},
		{name: "a click inside a character goes to its start", content: "e\u0301x", start: at(0, 0), move: func(e *TextEditor) { e.MoveTo(at(0, 1), false) }, want: at(0, 0)},
		{name: "a click on a column", content: "a\t中", start: at(0, 0), move: func(e *TextEditor) { e.MoveTo(e.PositionAtColumn(0, 5), false) }, want: at(0, 2)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := placed(tt.content, tt.start)
			tt.move(e)
			assert.Equal(t, tt.want, e.Caret().Cursor)
			assert.False(t, e.Selected())
		})
	}
}

func TestSelectionMoves(t *testing.T) {
	t.Run("extending selects from the cursor, and the anchor stays", func(t *testing.T) {
		e := placed("abc", at(0, 0))
		e.MoveRight(true)
		e.MoveRight(true)
		start, end, ok := e.Caret().Range()
		assert.True(t, ok)
		assert.Equal(t, at(0, 0), start)
		assert.Equal(t, at(0, 2), end)
		assert.Equal(t, "ab", e.SelectedText())
	})
	t.Run("selecting backwards keeps the range in order", func(t *testing.T) {
		e := placed("abc", at(0, 2))
		e.MoveLeft(true)
		start, end, _ := e.Caret().Range()
		assert.Equal(t, at(0, 1), start)
		assert.Equal(t, at(0, 2), end)
		assert.Equal(t, "b", e.SelectedText())
	})
	t.Run("left without extending goes to the selection's start", func(t *testing.T) {
		e := placed("abc", at(0, 0))
		e.MoveRight(true)
		e.MoveRight(true)
		e.MoveLeft(false)
		assert.Equal(t, at(0, 0), e.Caret().Cursor)
		assert.False(t, e.Selected())
	})
	t.Run("right without extending goes to the selection's end", func(t *testing.T) {
		e := placed("abc", at(0, 2))
		e.MoveLeft(true)
		e.MoveRight(false)
		assert.Equal(t, at(0, 2), e.Caret().Cursor)
		assert.False(t, e.Selected())
	})
	t.Run("a move without extending drops the selection", func(t *testing.T) {
		e := placed("abc", at(0, 0))
		e.MoveLineEnd(true)
		e.MoveWordLeft(false)
		assert.False(t, e.Selected())
	})
	t.Run("select all selects the whole text with the cursor at its end", func(t *testing.T) {
		e := placed("ab\r\ncd\r\n", at(1, 1))
		e.SelectAll()
		assert.Equal(t, "ab\ncd\n", e.SelectedText(), "line breaks are \\n whatever the file has")
		assert.Equal(t, at(2, 0), e.Caret().Cursor)
	})
	t.Run("selected text has \\n for each line break", func(t *testing.T) {
		e := placed("ab\r\ncd\nef", at(0, 1))
		e.MoveTo(at(2, 1), true)
		assert.Equal(t, "b\ncd\ne", e.SelectedText())
	})
}

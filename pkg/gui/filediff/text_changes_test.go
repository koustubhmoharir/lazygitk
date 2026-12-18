package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// selectRange puts the cursor at start and extends the selection to end.
func selectRange(e *TextEditor, start Position, end Position) {
	e.MoveTo(start, false)
	e.MoveTo(end, true)
}

// changeCase is one change made to a content, and what the content and cursor are after it.
type changeCase struct {
	name    string
	content string
	start   Position
	act     func(e *TextEditor)
	want    string
	cursor  Position
}

func runChangeCases(t *testing.T, cases []changeCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			e := placed(tt.content, tt.start)
			tt.act(e)
			assert.Equal(t, tt.want, textOf(e))
			assert.Equal(t, tt.cursor, e.Caret().Cursor)
		})
	}
}

func TestTypingAndPaste(t *testing.T) {
	runChangeCases(t, []changeCase{
		{name: "typing in the middle", content: "ab\ncd", start: at(0, 1), act: func(e *TextEditor) { e.Type("X") }, want: "aXb\ncd", cursor: at(0, 2)},
		{name: "typing keeps a file with no final newline", content: "a\nb", start: at(1, 1), act: func(e *TextEditor) { e.Type("c") }, want: "a\nbc", cursor: at(1, 2)},
		{name: "typing on the empty line after a final newline", content: "ab\r\n", start: at(1, 0), act: func(e *TextEditor) { e.Type("x") }, want: "ab\r\nx", cursor: at(1, 1)},
		{name: "typing into no lines", content: "", start: at(0, 0), act: func(e *TextEditor) { e.Type("a") }, want: "a", cursor: at(0, 1)},
		{name: "a combining mark after a letter", content: "e", start: at(0, 1), act: func(e *TextEditor) { e.Type("\u0301") }, want: "e\u0301", cursor: at(0, 3)},
		{name: "a letter before a combining mark goes past both", content: "\u0301x", start: at(0, 0), act: func(e *TextEditor) { e.Type("e") }, want: "e\u0301x", cursor: at(0, 3)},
		{name: "a tab character", content: "ab", start: at(0, 1), act: func(e *TextEditor) { e.Type("\t") }, want: "a\tb", cursor: at(0, 2)},
		{name: "a wide character", content: "ab", start: at(0, 1), act: func(e *TextEditor) { e.Type("中") }, want: "a中b", cursor: at(0, 4)},
		{name: "typed text with a line break", content: "ab", start: at(0, 1), act: func(e *TextEditor) { e.Type("X\nY") }, want: "aX\nYb", cursor: at(1, 1)},
		{name: "typing over a selection", content: "abc", start: at(0, 1), act: func(e *TextEditor) {
			selectRange(e, at(0, 1), at(0, 2))
			e.Type("X")
		}, want: "aXc", cursor: at(0, 2)},
		{name: "lone CR inside a line stays", content: "a\rb\n", start: at(0, 3), act: func(e *TextEditor) { e.Type("X") }, want: "a\rbX\n", cursor: at(0, 4)},
		{name: "untouched lines keep their endings", content: "a\r\nb\nc\r", start: at(1, 1), act: func(e *TextEditor) { e.Type("X") }, want: "a\r\nbX\nc\r", cursor: at(1, 2)},
		{name: "paste into an LF file takes its LF breaks, for CRLF text too", content: "ab\ncd", start: at(0, 1), act: func(e *TextEditor) { e.Paste("1\r\n2") }, want: "a1\n2b\ncd", cursor: at(1, 1)},
		{name: "paste with each kind of break in a CRLF file", content: "ab\r\ncd", start: at(0, 1), act: func(e *TextEditor) { e.Paste("1\n2\r\n3\r4") }, want: "a1\r\n2\r\n3\r\n4b\r\ncd", cursor: at(3, 1)},
		{name: "paste at the end of a file with no endings uses LF", content: "ab", start: at(0, 2), act: func(e *TextEditor) { e.Paste("x\ny") }, want: "abx\ny", cursor: at(1, 1)},
		{name: "paste into the last line of a CRLF file uses the common CRLF", content: "a\r\nb", start: at(1, 1), act: func(e *TextEditor) { e.Paste("1\n2") }, want: "a\r\nb1\r\n2", cursor: at(2, 1)},
		{name: "paste replaces the selection", content: "abcd", start: at(0, 1), act: func(e *TextEditor) {
			selectRange(e, at(0, 1), at(0, 3))
			e.Paste("X")
		}, want: "aXd", cursor: at(0, 2)},
		{name: "paste does not copy indentation", content: "  x", start: at(0, 2), act: func(e *TextEditor) { e.Paste("a\nb") }, want: "  a\nbx", cursor: at(1, 1)},
	})
}

func TestNewLine(t *testing.T) {
	runChangeCases(t, []changeCase{
		{name: "an LF file", content: "ab", start: at(0, 1), act: func(e *TextEditor) { e.NewLine() }, want: "a\nb", cursor: at(1, 0)},
		{name: "a CRLF file", content: "ab\r\ncd", start: at(0, 1), act: func(e *TextEditor) { e.NewLine() }, want: "a\r\nb\r\ncd", cursor: at(1, 0)},
		{name: "the last line with no ending takes the file's common ending", content: "a\r\nb", start: at(1, 1), act: func(e *TextEditor) { e.NewLine() }, want: "a\r\nb\r\n", cursor: at(2, 0)},
		{name: "a file with no endings takes LF", content: "a", start: at(0, 1), act: func(e *TextEditor) { e.NewLine() }, want: "a\n", cursor: at(1, 0)},
		{name: "a file with as many of each takes LF", content: "a\r\nb\nc", start: at(2, 1), act: func(e *TextEditor) { e.NewLine() }, want: "a\r\nb\nc\n", cursor: at(3, 0)},
		{name: "the new line starts with the leading whitespace", content: "  ab", start: at(0, 3), act: func(e *TextEditor) { e.NewLine() }, want: "  a\n  b", cursor: at(1, 2)},
		{name: "a tab is copied", content: "\tab", start: at(0, 3), act: func(e *TextEditor) { e.NewLine() }, want: "\tab\n\t", cursor: at(1, 1)},
		{name: "inside the indentation only what is before the cursor is copied", content: "    x", start: at(0, 2), act: func(e *TextEditor) { e.NewLine() }, want: "  \n    x", cursor: at(1, 2)},
		{name: "a new line replaces the selection", content: "abc", start: at(0, 1), act: func(e *TextEditor) {
			selectRange(e, at(0, 1), at(0, 2))
			e.NewLine()
		}, want: "a\nc", cursor: at(1, 0)},
		{name: "a new line after a final newline", content: "ab\n", start: at(1, 0), act: func(e *TextEditor) { e.NewLine() }, want: "ab\n\n", cursor: at(2, 0)},
	})
}

func TestDeletes(t *testing.T) {
	runChangeCases(t, []changeCase{
		{name: "backspace joins LF lines", content: "ab\ncd", start: at(1, 0), act: func(e *TextEditor) { e.Backspace() }, want: "abcd", cursor: at(0, 2)},
		{name: "backspace joins, keeping the last joined line's ending", content: "a\r\nb\ncd", start: at(1, 0), act: func(e *TextEditor) { e.Backspace() }, want: "ab\ncd", cursor: at(0, 1)},
		{name: "backspace on the empty line after a final newline removes the newline", content: "ab\r\n", start: at(1, 0), act: func(e *TextEditor) { e.Backspace() }, want: "ab", cursor: at(0, 2)},
		{name: "backspace removes a whole cluster", content: "e\u0301", start: at(0, 3), act: func(e *TextEditor) { e.Backspace() }, want: "", cursor: at(0, 0)},
		{name: "backspace removes a letter and its mark as one cluster", content: "xe\u0301y", start: at(0, 4), act: func(e *TextEditor) { e.Backspace() }, want: "xy", cursor: at(0, 1)},
		{name: "backspace after a letter with a mark removes the last character", content: "xe\u0301y", start: at(0, 5), act: func(e *TextEditor) { e.Backspace() }, want: "xe\u0301", cursor: at(0, 4)},
		{name: "backspace removes a wide character", content: "中a", start: at(0, 4), act: func(e *TextEditor) { e.Backspace() }, want: "中", cursor: at(0, 3)},
		{name: "backspace removes an invalid byte", content: "a\xff", start: at(0, 2), act: func(e *TextEditor) { e.Backspace() }, want: "a", cursor: at(0, 1)},
		{name: "backspace at the start does nothing", content: "ab", start: at(0, 0), act: func(e *TextEditor) { e.Backspace() }, want: "ab", cursor: at(0, 0)},
		{name: "backspace removes the selection", content: "abcd", start: at(0, 1), act: func(e *TextEditor) {
			selectRange(e, at(0, 1), at(0, 3))
			e.Backspace()
		}, want: "ad", cursor: at(0, 1)},
		{name: "delete removes the next character", content: "ab", start: at(0, 0), act: func(e *TextEditor) { e.Delete() }, want: "b", cursor: at(0, 0)},
		{name: "delete at a line end joins the next line", content: "ab\ncd", start: at(0, 2), act: func(e *TextEditor) { e.Delete() }, want: "abcd", cursor: at(0, 2)},
		{name: "delete at the end of a final newline joins the empty line", content: "ab\r\n", start: at(0, 2), act: func(e *TextEditor) { e.Delete() }, want: "ab", cursor: at(0, 2)},
		{name: "delete at the end of the document does nothing", content: "ab", start: at(0, 2), act: func(e *TextEditor) { e.Delete() }, want: "ab", cursor: at(0, 2)},
		{name: "delete on the empty line after a final newline does nothing", content: "ab\n", start: at(1, 0), act: func(e *TextEditor) { e.Delete() }, want: "ab\n", cursor: at(1, 0)},
		{name: "delete removes the selection", content: "abcd", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 1), at(0, 3))
			e.Delete()
		}, want: "ad", cursor: at(0, 1)},
		{name: "word left deletes the word and the spaces before the cursor", content: "foo bar", start: at(0, 7), act: func(e *TextEditor) { e.DeleteWordLeft() }, want: "foo ", cursor: at(0, 4)},
		{name: "word left deletes a run of separators", content: "a..b", start: at(0, 3), act: func(e *TextEditor) { e.DeleteWordLeft() }, want: "ab", cursor: at(0, 1)},
		{name: "word left at a line start joins the line before", content: "ab\ncd", start: at(1, 0), act: func(e *TextEditor) { e.DeleteWordLeft() }, want: "abcd", cursor: at(0, 2)},
		{name: "word right deletes the word after the cursor", content: "foo bar", start: at(0, 0), act: func(e *TextEditor) { e.DeleteWordRight() }, want: " bar", cursor: at(0, 0)},
		{name: "word right at a line end joins the next line", content: "ab\ncd", start: at(0, 2), act: func(e *TextEditor) { e.DeleteWordRight() }, want: "abcd", cursor: at(0, 2)},
		{name: "word delete replaces the selection", content: "foo bar", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 1), at(0, 3))
			e.DeleteWordRight()
		}, want: "f bar", cursor: at(0, 1)},
		{name: "cut removes the selected text", content: "abc", start: at(0, 0), act: func(e *TextEditor) {
			selectRange(e, at(0, 0), at(0, 2))
			assert.True(t, e.Cut())
		}, want: "c", cursor: at(0, 0)},
	})
}

func TestCutWithoutSelectionDoesNothing(t *testing.T) {
	e := placed("abc", at(0, 1))
	assert.False(t, e.Cut())
	assert.Equal(t, "abc", textOf(e))
}

func TestEndingsOfBreaksFromAFileWithoutNewlines(t *testing.T) {
	// The first line break in a file with no line endings is LF, and the file then ends in a newline.
	e := placed("a", at(0, 1))
	e.Type("\n")
	assert.Equal(t, "a\n", textOf(e))
	assert.Equal(t, at(1, 0), e.Caret().Cursor)
}

func TestTypingCreatesAFileThatDoesNotExist(t *testing.T) {
	buffer := NewBuffer(Document{})
	e := NewTextEditor(buffer, 4)
	assert.True(t, e.Type("a"))
	assert.True(t, buffer.Document().Exists, "the first text creates the file")
	assert.Equal(t, "a", textOf(e))

	assert.True(t, e.Backspace())
	assert.True(t, buffer.Document().Exists, "a file emptied of text is an empty file, not a missing one")
	assert.Equal(t, "", textOf(e))
}

func TestEnterCreatesAFileThatDoesNotExist(t *testing.T) {
	buffer := NewBuffer(Document{})
	e := NewTextEditor(buffer, 4)
	assert.True(t, e.NewLine())
	assert.True(t, buffer.Document().Exists)
	assert.Equal(t, "\n", textOf(e))
}

func TestNothingChangesWhenTextIsEmpty(t *testing.T) {
	e := placed("ab", at(0, 1))
	assert.False(t, e.Type(""))
	assert.False(t, e.Paste(""))
	assert.Equal(t, "ab", textOf(e))
}

package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// typeEach types each character of the text as its own keystroke.
func typeEach(e *TextEditor, text string) {
	for _, r := range text {
		e.Type(string(r))
	}
}

func TestTypedCharactersInARowAreOneStep(t *testing.T) {
	e := editorOn("")
	typeEach(e, "abc")
	assert.True(t, e.Undo())
	assert.Equal(t, "", textOf(e))
	assert.False(t, e.Undo(), "one undo takes back the whole run")
	assert.True(t, e.Redo())
	assert.Equal(t, "abc", textOf(e))
	assert.Equal(t, at(0, 3), e.Caret().Cursor)
}

func TestMoveEndsARunOfTyping(t *testing.T) {
	e := editorOn("")
	typeEach(e, "ab")
	e.MoveLeft(false)
	e.MoveRight(false)
	typeEach(e, "c")
	e.Undo()
	assert.Equal(t, "ab", textOf(e))
	e.Undo()
	assert.Equal(t, "", textOf(e))
}

func TestAWordStartingAfterSpaceEndsARunOfTyping(t *testing.T) {
	e := editorOn("")
	typeEach(e, "ab cd")
	e.Undo()
	assert.Equal(t, "ab ", textOf(e), "the space stays with the word before it")
	e.Undo()
	assert.Equal(t, "", textOf(e))
}

func TestRepeatedBackspacesAreOneStep(t *testing.T) {
	e := placed("abc", at(0, 3))
	e.Backspace()
	e.Backspace()
	assert.Equal(t, "a", textOf(e))
	assert.True(t, e.Undo())
	assert.Equal(t, "abc", textOf(e))
	assert.Equal(t, at(0, 3), e.Caret().Cursor, "undo puts the cursor back where the run began")
	assert.False(t, e.Undo())
}

func TestRepeatedBackspacesJoiningLinesAreOneStep(t *testing.T) {
	e := placed("a\nb\nc", at(2, 0))
	e.Backspace()
	e.Backspace()
	assert.Equal(t, "a\nc", textOf(e), "the first joins the lines and the second deletes a character of the joined one")
	e.Undo()
	assert.Equal(t, "a\nb\nc", textOf(e))
	assert.Equal(t, at(2, 0), e.Caret().Cursor)
	assert.False(t, e.Undo())
}

func TestRepeatedDeletesAreOneStep(t *testing.T) {
	e := placed("abc", at(0, 0))
	e.Delete()
	e.Delete()
	e.Undo()
	assert.Equal(t, "abc", textOf(e))
	assert.False(t, e.Undo())
}

func TestTypingThenBackspaceAreSeparateSteps(t *testing.T) {
	e := editorOn("")
	e.Type("a")
	e.Backspace()
	e.Undo()
	assert.Equal(t, "a", textOf(e))
	e.Undo()
	assert.Equal(t, "", textOf(e))
}

func TestPasteNewLineAndWordDeleteAreSteps(t *testing.T) {
	e := editorOn("")
	e.Type("a")
	e.Paste("b")
	e.Type("c")
	e.Undo()
	assert.Equal(t, "ab", textOf(e))
	e.Undo()
	assert.Equal(t, "a", textOf(e))

	e = editorOn("")
	e.Type("a")
	e.NewLine()
	e.Type("b")
	e.Undo()
	assert.Equal(t, "a\n", textOf(e))
	e.Undo()
	assert.Equal(t, "a", textOf(e))

	e = placed("foo bar", at(0, 7))
	e.DeleteWordLeft()
	e.Undo()
	assert.Equal(t, "foo bar", textOf(e))
}

func TestTypingAndDeletingAgainIsNotModified(t *testing.T) {
	buffer := NewBuffer(Document{Exists: true})
	e := NewTextEditor(buffer, 4)
	e.Type("x")
	assert.True(t, buffer.Modified())
	e.Backspace()
	assert.False(t, buffer.Modified())
}

func TestSaveEndsTheStep(t *testing.T) {
	buffer := NewBuffer(NewDocument("\n"))
	e := NewTextEditor(buffer, 4)
	e.Type("a")
	buffer.MarkSaved()
	e.Type("b")
	e.Undo()
	assert.Equal(t, "a\n", textOf(e), "undo comes back to the saved text")
	assert.False(t, buffer.Modified())
	e.Undo()
	assert.True(t, buffer.Modified())
}

func TestUndoPutsTheSelectionBack(t *testing.T) {
	e := placed("abc", at(0, 1))
	selectRange(e, at(0, 1), at(0, 2))
	e.Type("X")
	assert.Equal(t, "aXc", textOf(e))
	e.Undo()
	assert.Equal(t, "abc", textOf(e))
	start, end, ok := e.Caret().Range()
	assert.True(t, ok, "the selection that was replaced is selected again")
	assert.Equal(t, at(0, 1), start)
	assert.Equal(t, at(0, 2), end)

	e.Redo()
	assert.Equal(t, "aXc", textOf(e))
	assert.Equal(t, at(0, 2), e.Caret().Cursor)
	assert.False(t, e.Selected())
}

func TestNewChangeDropsRedo(t *testing.T) {
	e := editorOn("")
	e.Type("a")
	e.Undo()
	e.Type("b")
	assert.False(t, e.Redo())
	assert.Equal(t, "b", textOf(e))
}

func TestUndoOfAChangeMadeWithoutAnEditor(t *testing.T) {
	buffer := NewBuffer(NewDocument("a\nb\n"))
	e := NewTextEditor(buffer, 4)
	e.MoveTo(at(1, 1), false)
	buffer.Apply(replaceEdit(0, linesOf("a"), linesOf("X")))
	e.resync()
	assert.Equal(t, "X\nb\n", textOf(e))

	assert.True(t, e.Undo())
	assert.Equal(t, "a\nb\n", textOf(e))
	assert.Equal(t, at(0, 0), e.Caret().Cursor, "with no cursor recorded, undo goes to the start of the change's line")
}

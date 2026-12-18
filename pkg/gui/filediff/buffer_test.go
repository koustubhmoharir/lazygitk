package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// replaceEdit returns an edit that replaces the removed lines at start with the added lines,
// for a file that exists before and after.
func replaceEdit(start int, removed, added []Line) Edit {
	return Edit{
		Replacements: []Replacement{{Start: start, Removed: removed, Added: added}},
		ExistsBefore: true,
		ExistsAfter:  true,
	}
}

func TestBufferUndoAndRedo(t *testing.T) {
	buffer := NewBuffer(NewDocument("a\nb\n"))

	buffer.Apply(replaceEdit(1, linesOf("b"), linesOf("X")))
	assert.Equal(t, "a\nX\n", buffer.Document().Content())

	line, ok := buffer.Undo()
	assert.True(t, ok)
	assert.Equal(t, 1, line, "undo reports where the change was")
	assert.Equal(t, "a\nb\n", buffer.Document().Content())

	line, ok = buffer.Redo()
	assert.True(t, ok)
	assert.Equal(t, 1, line)
	assert.Equal(t, "a\nX\n", buffer.Document().Content())

	_, ok = buffer.Undo()
	assert.True(t, ok)
	_, ok = buffer.Undo()
	assert.False(t, ok, "nothing is left to undo")
	assert.Equal(t, "a\nb\n", buffer.Document().Content())
}

func TestBufferNewChangeDropsRedoSteps(t *testing.T) {
	buffer := NewBuffer(NewDocument("a\nb\n"))
	buffer.Apply(replaceEdit(0, linesOf("a"), linesOf("X")))
	_, _ = buffer.Undo()

	buffer.Apply(replaceEdit(1, linesOf("b"), linesOf("Y")))

	_, ok := buffer.Redo()
	assert.False(t, ok)
	assert.Equal(t, "a\nY\n", buffer.Document().Content())
}

func TestBufferEmptyEditIsNotAStep(t *testing.T) {
	buffer := NewBuffer(NewDocument("a\n"))

	buffer.Apply(Edit{ExistsBefore: true, ExistsAfter: true})

	_, ok := buffer.Undo()
	assert.False(t, ok)
	assert.False(t, buffer.Modified())
}

func TestBufferUndoesExistence(t *testing.T) {
	buffer := NewBuffer(Document{})

	buffer.Apply(Edit{
		Replacements: []Replacement{{Start: 0, Added: linesOf("a")}},
		ExistsAfter:  true,
	})
	assert.True(t, buffer.Document().Exists)
	assert.True(t, buffer.Modified())

	_, _ = buffer.Undo()
	assert.False(t, buffer.Document().Exists, "a file that did not exist is not an empty one")
	assert.False(t, buffer.Modified())
}

func TestBufferUndoesReplacementsInOrder(t *testing.T) {
	buffer := NewBuffer(NewDocument("a\nb\nc\nd\n"))
	// The second replacement's start is in the lines the first one left.
	buffer.Apply(Edit{
		Replacements: []Replacement{
			{Start: 0, Removed: linesOf("a"), Added: linesOf("X", "Y")},
			{Start: 3, Removed: linesOf("c"), Added: nil},
		},
		ExistsBefore: true,
		ExistsAfter:  true,
	})
	assert.Equal(t, "X\nY\nb\nd\n", buffer.Document().Content())

	line, ok := buffer.Undo()
	assert.True(t, ok)
	assert.Equal(t, 0, line)
	assert.Equal(t, "a\nb\nc\nd\n", buffer.Document().Content())
}

func TestBufferModifiedIsByContent(t *testing.T) {
	buffer := NewBuffer(NewDocument("a\n"))

	buffer.Apply(replaceEdit(0, linesOf("a"), linesOf("b")))
	assert.True(t, buffer.Modified())

	buffer.Apply(replaceEdit(0, linesOf("b"), linesOf("a")))
	assert.False(t, buffer.Modified(), "editing back to the loaded content is unmodified")
}

func TestBufferSaveKeepsUndoHistory(t *testing.T) {
	buffer := NewBuffer(NewDocument("a\n"))
	buffer.Apply(replaceEdit(0, linesOf("a"), linesOf("b")))

	buffer.MarkSaved()
	assert.False(t, buffer.Modified())

	_, ok := buffer.Undo()
	assert.True(t, ok, "a saved change can still be undone")
	assert.Equal(t, "a\n", buffer.Document().Content())
	assert.True(t, buffer.Modified(), "undoing past the save is a modification")
}

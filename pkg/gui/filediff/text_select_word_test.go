package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSelectWordAtSelectsTheWordTheCursorIsIn(t *testing.T) {
	e := NewTextEditor(NewBuffer(NewDocument("alpha beta\n")), 4)
	e.SelectWordAt(at(0, 7))
	start, end, ok := e.Caret().Range()
	assert.True(t, ok)
	assert.Equal(t, at(0, 6), start)
	assert.Equal(t, at(0, 10), end)
	assert.Equal(t, "beta", e.SelectedText())

	e.SelectWordAt(at(0, 5))
	assert.Equal(t, "", e.SelectedText(), "a space selects nothing, and only moves the cursor")
	assert.Equal(t, at(0, 5), e.Caret().Cursor)
}

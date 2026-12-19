package gocui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestPasteEventEndsWithOnPasteEnd: a bracketed paste is marked by its start and end events. The end
// hands the paste over once, after IsPasting is cleared, so that the text collected in between can be
// made one change by the handler.
func TestPasteEventEndsWithOnPasteEnd(t *testing.T) {
	g := newTestGui(t)
	ends := 0
	pastingAtEnd := true
	g.OnPasteEnd = func() error {
		ends++
		pastingAtEnd = g.IsPasting
		return nil
	}

	assert.NoError(t, g.handleEvent(&GocuiEvent{Type: eventPaste, Start: true}))
	assert.True(t, g.IsPasting, "the paste is marked from its start")
	assert.Equal(t, 0, ends, "the paste is not handed over before its end")

	assert.NoError(t, g.handleEvent(&GocuiEvent{Type: eventPaste, Start: false}))
	assert.False(t, g.IsPasting, "the paste is no longer marked after its end")
	assert.Equal(t, 1, ends)
	assert.False(t, pastingAtEnd, "the handler runs after the paste is cleared")
}

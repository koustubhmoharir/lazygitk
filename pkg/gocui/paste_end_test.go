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

// TestPasteIsDrawnAtItsEnd: nothing is laid out or drawn between the keys of a paste.
func TestPasteIsDrawnAtItsEnd(t *testing.T) {
	g := newTestGui(t)
	layouts := 0
	g.SetManagerFunc(func(*Gui) error {
		layouts++
		return nil
	})
	process := func(ev GocuiEvent) {
		g.gEvents <- ev
		assert.NoError(t, g.processEvent())
	}

	process(GocuiEvent{Type: eventPaste, Start: true})
	process(GocuiEvent{Type: eventKey, Key: NewKeyRune('a')})
	assert.Equal(t, 0, layouts)

	process(GocuiEvent{Type: eventPaste, Start: false})
	assert.Positive(t, layouts)
}

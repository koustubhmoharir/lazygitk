package gocui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestBlockedEscapeIsHandledOrBuffered: while input is blocked, an Escape that
// OnBlockedEscape handles is not buffered. An Escape it does not handle is
// buffered with the other keys, in the order they came.
func TestBlockedEscapeIsHandledOrBuffered(t *testing.T) {
	g := newTestGui(t)
	g.BeginBlockingEvents()
	handled := true
	offered := 0
	g.OnBlockedEscape = func() bool {
		offered++
		return handled
	}
	key := func(k Key) *GocuiEvent { return &GocuiEvent{Type: eventKey, Key: k} }

	assert.NoError(t, g.handleEvent(key(NewKey(KeyName('a'), "a", ModNone))))
	assert.NoError(t, g.handleEvent(key(NewKeyName(KeyEsc))))
	assert.Equal(t, 1, offered)
	assert.Len(t, g.bufferedKeyEvents, 1, "a handled Escape is not buffered")

	handled = false
	assert.NoError(t, g.handleEvent(key(NewKeyName(KeyEsc))))
	assert.NoError(t, g.handleEvent(key(NewKey(KeyName('b'), "b", ModNone))))
	assert.Equal(t, 2, offered)
	assert.Len(t, g.bufferedKeyEvents, 3, "an unhandled Escape is buffered as before")
	assert.Equal(t, "a", g.bufferedKeyEvents[0].Key.str)
	assert.Equal(t, KeyEsc, g.bufferedKeyEvents[1].Key.KeyName())
	assert.Equal(t, "b", g.bufferedKeyEvents[2].Key.str)
}

// TestEscapeIsNotOfferedWhileInputIsLetThrough: a popup that the blocked
// operation waits on gets its Escape, so the hook is not offered it.
func TestEscapeIsNotOfferedWhileInputIsLetThrough(t *testing.T) {
	g := newTestGui(t)
	g.BeginBlockingEvents()
	g.LetBlockedInputThrough()
	g.OnBlockedEscape = func() bool {
		t.Error("the hook must not be offered an Escape that is let through")
		return true
	}

	assert.NoError(t, g.handleEvent(&GocuiEvent{Type: eventKey, Key: NewKeyName(KeyEsc)}))
	assert.Empty(t, g.bufferedKeyEvents)
	g.EndLettingBlockedInputThrough()
	g.EndBlockingEvents()
}

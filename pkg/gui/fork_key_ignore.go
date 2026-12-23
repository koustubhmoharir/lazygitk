package gui

import (
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// forkKeyIgnoreDuration is how long keys are ignored after a group key with
// nothing applicable in the focused pane. Each ignored key restarts it.
const forkKeyIgnoreDuration = 500 * time.Millisecond

// forkKeyIgnore is the window that follows such a group key, so the rest of a
// mistyped path cannot run another command. It has no timer or goroutine: a key
// that arrives after the deadline closes the window. Only the UI thread uses it.
type forkKeyIgnore struct {
	// now is the clock. Nil means time.Now, so the zero value is ready to use.
	now      func() time.Time
	active   bool
	deadline time.Time
	ctx      types.Context
}

// start opens the window in the given context.
func (w *forkKeyIgnore) start(ctx types.Context) {
	w.active = true
	w.ctx = ctx
	w.deadline = w.clock().Add(forkKeyIgnoreDuration)
}

// ignores reports whether the window swallows key. It closes the window when
// the deadline has passed, when the context has changed, when the focused view
// is editable, and on Escape, which then runs normally. Keys outside the ignored
// set pass without extending the window.
func (w *forkKeyIgnore) ignores(key gocui.Key, current types.Context, editable bool) bool {
	if !w.active {
		return false
	}
	now := w.clock()
	if key.KeyName() == gocui.KeyEsc || !now.Before(w.deadline) || current != w.ctx || editable {
		w.active = false
		return false
	}
	if !forkIgnorableKey(key) {
		return false
	}
	w.deadline = now.Add(forkKeyIgnoreDuration)
	return true
}

func (w *forkKeyIgnore) clock() time.Time {
	if w.now == nil {
		return time.Now()
	}
	return w.now()
}

// forkIgnorableKey is the window's key set: printable keys, Space, Enter, Tab,
// Shift+Tab, Delete and function keys, each with or without Shift where the
// spec allows it. Ctrl, Alt and Meta keys, mouse keys, arrows, Home, End, page
// keys, Escape, Backspace and Insert are not ignored.
func forkIgnorableKey(key gocui.Key) bool {
	mod := key.Mod()
	shiftOnly := mod&^gocui.ModShift == gocui.ModNone
	switch name := key.KeyName(); {
	case name == gocui.KeyName(tcell.KeyRune):
		// Shift+letter is a printable key. Space arrives as a rune too.
		return key.Str() != "" && shiftOnly
	case name == gocui.KeyEnter, name == gocui.KeyDelete:
		return mod == gocui.ModNone
	case name == gocui.KeyTab, name == gocui.KeyBacktab:
		return shiftOnly
	case name >= gocui.KeyName(tcell.KeyF1) && name <= gocui.KeyName(tcell.KeyF55):
		// F56 to F64 are gocui's placeholder names for mouse and combined keys.
		return shiftOnly
	}
	return false
}

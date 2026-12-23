package gui

import (
	"testing"
	"time"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/keymap"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// forkKeyIgnoreClock is a fake clock that the test moves by hand. at gives the
// time d after the fixed base, so offsets do not accumulate.
type forkKeyIgnoreClock struct {
	base time.Time
	now  time.Time
}

func (c *forkKeyIgnoreClock) at(d time.Duration) time.Time { return c.base.Add(d) }

func newForkKeyIgnoreUnderTest() (*forkKeyIgnore, *forkKeyIgnoreClock) {
	base := time.Unix(1000, 0)
	clock := &forkKeyIgnoreClock{base: base, now: base}
	w := &forkKeyIgnore{now: func() time.Time { return clock.now }}
	return w, clock
}

func TestForkIgnorableKey(t *testing.T) {
	tests := []struct {
		name string
		key  gocui.Key
		want bool
	}{
		{"letter", gocui.NewKeyRune('x'), true},
		{"shifted letter", gocui.NewKeyStrMod("X", gocui.ModShift), true},
		{"digit", gocui.NewKeyRune('7'), true},
		{"symbol", gocui.NewKeyRune('?'), true},
		{"space", gocui.NewKeyRune(' '), true},
		{"enter", gocui.NewKeyName(gocui.KeyEnter), true},
		{"tab", gocui.NewKeyName(gocui.KeyTab), true},
		{"shift+tab as tab", gocui.NewKey(gocui.KeyTab, "", gocui.ModShift), true},
		{"shift+tab as backtab", gocui.NewKeyName(gocui.KeyBacktab), true},
		{"delete", gocui.NewKeyName(gocui.KeyDelete), true},
		{"f1", gocui.NewKeyName(gocui.KeyF1), true},
		{"shift+f1", gocui.NewKey(gocui.KeyF1, "", gocui.ModShift), true},
		{"f12", gocui.NewKeyName(gocui.KeyF12), true},
		{"f5 with shift", gocui.NewKey(gocui.KeyF5, "", gocui.ModShift), true},
		{"escape", gocui.NewKeyName(gocui.KeyEsc), false},
		{"up arrow", gocui.NewKeyName(gocui.KeyArrowUp), false},
		{"shift+up arrow", gocui.NewKey(gocui.KeyArrowUp, "", gocui.ModShift), false},
		{"left arrow", gocui.NewKeyName(gocui.KeyArrowLeft), false},
		{"home", gocui.NewKeyName(gocui.KeyHome), false},
		{"end", gocui.NewKeyName(gocui.KeyEnd), false},
		{"page up", gocui.NewKeyName(gocui.KeyPgup), false},
		{"page down", gocui.NewKeyName(gocui.KeyPgdn), false},
		{"ctrl letter", gocui.NewKeyStrMod("b", gocui.ModCtrl), false},
		{"alt letter", gocui.NewKeyStrMod("b", gocui.ModAlt), false},
		{"alt enter", gocui.NewKey(gocui.KeyEnter, "", gocui.ModAlt), false},
		{"ctrl tab", gocui.NewKey(gocui.KeyTab, "", gocui.ModCtrl), false},
		{"ctrl f1", gocui.NewKey(gocui.KeyF1, "", gocui.ModCtrl), false},
		{"alt f1", gocui.NewKey(gocui.KeyF1, "", gocui.ModAlt), false},
		{"ctrl space", gocui.NewKeyStrMod(" ", gocui.ModCtrl), false},
		{"mouse left", gocui.NewKeyName(gocui.MouseLeft), false},
		{"mouse wheel up", gocui.NewKeyName(gocui.MouseWheelUp), false},
		{"shift arrow placeholder", gocui.NewKeyName(gocui.KeyShiftArrowUp), false},
		// Not settled by the spec: left out of the set, so not ignored.
		{"backspace", gocui.NewKeyName(gocui.KeyBackspace), false},
		{"insert", gocui.NewKeyName(gocui.KeyInsert), false},
		{"shift+enter", gocui.NewKey(gocui.KeyEnter, "", gocui.ModShift), false},
		{"shift+delete", gocui.NewKey(gocui.KeyDelete, "", gocui.ModShift), false},
		{"meta letter", gocui.NewKeyStrMod("b", gocui.ModMeta), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, forkIgnorableKey(test.key))
		})
	}
}

func TestForkKeyIgnoreWindowEdges(t *testing.T) {
	ctx := &forkDispatchContext{name: "files", kind: types.SIDE_CONTEXT}
	x := gocui.NewKeyRune('x')

	w, clock := newForkKeyIgnoreUnderTest()
	assert.False(t, w.ignores(x, ctx, false), "no window before start")

	w.start(ctx)
	clock.now = clock.at(499 * time.Millisecond)
	assert.True(t, w.ignores(x, ctx, false), "ignored at 499ms")

	w, clock = newForkKeyIgnoreUnderTest()
	w.start(ctx)
	clock.now = clock.at(500 * time.Millisecond)
	assert.False(t, w.ignores(x, ctx, false), "not ignored at 500ms")
}

func TestForkKeyIgnoreEachKeyExtendsWindow(t *testing.T) {
	ctx := &forkDispatchContext{name: "files", kind: types.SIDE_CONTEXT}
	w, clock := newForkKeyIgnoreUnderTest()
	w.start(ctx)
	for _, offset := range []time.Duration{400, 800, 1200} {
		clock.now = clock.at(offset * time.Millisecond)
		assert.True(t, w.ignores(gocui.NewKeyRune('x'), ctx, false), "ignored at %v", offset*time.Millisecond)
	}
	// The last key was at 1200ms, so the window now runs to 1700ms.
	clock.now = clock.at(1699 * time.Millisecond)
	assert.True(t, w.ignores(gocui.NewKeyRune('x'), ctx, false))
}

func TestForkKeyIgnoreEscapeEndsWindow(t *testing.T) {
	ctx := &forkDispatchContext{name: "files", kind: types.SIDE_CONTEXT}
	w, clock := newForkKeyIgnoreUnderTest()
	w.start(ctx)
	clock.now = clock.at(100 * time.Millisecond)
	assert.False(t, w.ignores(gocui.NewKeyName(gocui.KeyEsc), ctx, false), "Escape runs normally")
	clock.now = clock.at(200 * time.Millisecond)
	assert.False(t, w.ignores(gocui.NewKeyRune('x'), ctx, false), "the window is closed by Escape")
}

func TestForkKeyIgnoreContextChangeEndsWindow(t *testing.T) {
	files := &forkDispatchContext{name: "files", kind: types.SIDE_CONTEXT}
	menu := &forkDispatchContext{name: "menu", kind: types.TEMPORARY_POPUP}
	w, clock := newForkKeyIgnoreUnderTest()
	w.start(files)
	clock.now = clock.at(100 * time.Millisecond)
	assert.False(t, w.ignores(gocui.NewKeyRune('x'), menu, false), "a popup ends the window")
	assert.False(t, w.ignores(gocui.NewKeyRune('x'), files, false), "and it stays closed")
}

func TestForkKeyIgnoreEditableViewIsUnaffected(t *testing.T) {
	ctx := &forkDispatchContext{name: "commitMessage", kind: types.MAIN_CONTEXT}
	w, clock := newForkKeyIgnoreUnderTest()
	w.start(ctx)
	clock.now = clock.at(100 * time.Millisecond)
	assert.False(t, w.ignores(gocui.NewKeyRune('x'), ctx, true))
}

func TestForkKeyIgnoreArrowPassesWithoutExtending(t *testing.T) {
	ctx := &forkDispatchContext{name: "files", kind: types.SIDE_CONTEXT}
	w, clock := newForkKeyIgnoreUnderTest()
	w.start(ctx)
	clock.now = clock.at(300 * time.Millisecond)
	assert.False(t, w.ignores(gocui.NewKeyName(gocui.KeyArrowDown), ctx, false))
	// The arrow did not extend the deadline, so the window still ends at 500ms.
	clock.now = clock.at(499 * time.Millisecond)
	assert.True(t, w.ignores(gocui.NewKeyRune('x'), ctx, false))
	clock.now = clock.at(999 * time.Millisecond)
	assert.False(t, w.ignores(gocui.NewKeyRune('x'), ctx, false), "the x at 499ms extended it only to 999ms")
}

func TestForkEmptyGroupInPane(t *testing.T) {
	applicable := &keymap.CommandTree{Bindings: []*types.Binding{{CommandID: "ok"}}}
	inapplicable := &types.Binding{
		CommandID: "wrong-pane", DefaultCommand: true,
		GetDisabledReason: func() *types.DisabledReason {
			return &types.DisabledReason{Text: "wrong pane", Inapplicable: true}
		},
	}
	empty := &keymap.CommandTree{Bindings: []*types.Binding{inapplicable}}
	group := func(tree *keymap.CommandTree) *keymap.CommandTree {
		return &keymap.CommandTree{Children: []keymap.CommandEdge{{Key: gocui.NewKeyRune('f'), Tree: tree}}}
	}
	single := &keymap.CommandTree{Bindings: []*types.Binding{inapplicable}}

	tests := []struct {
		name    string
		anyPane *keymap.CommandTree
		pane    *keymap.CommandTree
		want    bool
	}{
		{"group empty in this pane", group(applicable), group(empty), true},
		{"group with nothing in this pane", group(applicable), &keymap.CommandTree{}, true},
		{"group applicable in this pane opens a menu", group(applicable), group(applicable), false},
		{"plain single key that does nothing", single, single, false},
		{"single applicable leaf here", group(applicable), applicable, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, forkEmptyGroupInPane(test.anyPane, test.pane))
		})
	}
}

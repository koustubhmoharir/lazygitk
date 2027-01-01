package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	guicontext "github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// refEscapeUI is the GUI of the Escape tests: it reports the focused context, and ignores the
// refresh that a cleared selection asks for.
type refEscapeUI struct {
	refListTestGuiCommon
	current types.Context
}

func (ui *refEscapeUI) Context() types.IContextMgr { return refEscapeContexts{current: ui.current} }

func (ui *refEscapeUI) PostRefreshUpdate(types.Context) {}

// refEscapeContexts is the context manager of the Escape tests, with only the focused context.
type refEscapeContexts struct {
	types.IContextMgr
	current types.Context
}

func (mgr refEscapeContexts) Current() types.Context { return mgr.current }

type refEscapeTree struct{ tree *guicontext.ContextTree }

func (contexts refEscapeTree) Contexts() *guicontext.ContextTree { return contexts.tree }

// refEscapeFixture returns the quit actions of a Branches list over the names, focused on it, and
// the list.
func refEscapeFixture(names ...string) (*QuitActions, *guicontext.BranchesContext) {
	branches := make([]*models.Branch, 0, len(names))
	for _, name := range names {
		branches = append(branches, &models.Branch{Name: name})
	}
	cmn := common.NewDummyCommon()
	model := &types.Model{Branches: branches}
	list := guicontext.NewBranchesContext(refListTestCommon(cmn, model))
	ui := &refEscapeUI{refListTestGuiCommon: refListTestGuiCommon{model: model}, current: list}
	c := &ControllerCommon{HelperCommon: &helpers.HelperCommon{
		Common:       cmn,
		IGuiCommon:   ui,
		IGetContexts: refEscapeTree{tree: &guicontext.ContextTree{Branches: list}},
	}}
	return &QuitActions{c: c}, list
}

// escapeRefSteps runs the ref steps of Escape in upstream's order: the ref step first, then the
// upstream step, which clears a filter, as QuitActions.Escape does. It reports whether a step
// handled the key.
func escapeRefSteps(t *testing.T, quit *QuitActions, list *guicontext.BranchesContext) bool {
	t.Helper()
	handled, err := quit.forkRefSelectionEscape()
	assert.NoError(t, err)
	if handled {
		return true
	}
	if list.IsFiltering() {
		list.ClearFilter()
		return true
	}
	return false
}

func TestForkRefSelectionEscapeOrder(t *testing.T) {
	quit, list := refEscapeFixture("alpha", "bravo", "charlie", "delta")

	// A lone Shift run is cancelled first, and it does not join the set.
	list.SetSelection(0)
	list.ExpandNonStickyRange(1)
	assert.True(t, escapeRefSteps(t, quit, list))
	assert.False(t, list.IsSelectingRange())
	assert.False(t, list.HasRefSet())

	// With a set, a filter goes before the set: the set is kept while the filter is removed.
	list.SetSelection(0)
	list.ToggleRefSelection()
	list.SetSelection(2)
	list.ToggleRefSelection()
	list.SetSelection(0)
	list.SetFilter("a", false)
	assert.True(t, list.IsFiltering())
	assert.True(t, escapeRefSteps(t, quit, list))
	assert.True(t, list.HasRefSet(), "the filter's Escape keeps the set")
	assert.False(t, list.IsFiltering())

	// The next Escape clears the set.
	assert.True(t, escapeRefSteps(t, quit, list))
	assert.False(t, list.HasRefSet())
	assert.False(t, list.MultiSelectActive())
}

func TestForkRefSelectionEscapeLeavesOtherContextsAlone(t *testing.T) {
	quit, list := refEscapeFixture("alpha", "bravo")
	list.SetSelection(0)
	list.ToggleRefSelection()

	quit.c.IGuiCommon.(*refEscapeUI).current = guicontext.NewSimpleContext(guicontext.NewBaseContext(guicontext.NewBaseContextOpts{Key: "other"}))
	handled, err := quit.forkRefSelectionEscape()
	assert.NoError(t, err)
	assert.False(t, handled)
	assert.True(t, list.HasRefSet())
}

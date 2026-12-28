package gui

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestGateForFileComparison(t *testing.T) {
	bindings := []*types.Binding{
		{ViewName: "", CommandID: "app.quit"},
		{ViewName: "", CommandID: "some.new-global-command"},
		{ViewName: "", CommandID: "repo.switch-menu"},
		{ViewName: "main", CommandID: "diff.working-file.take"},
		{ViewName: "main", CommandID: "commit.create"},
		{ViewName: "main"},
		{ViewName: "menu", CommandID: "anything"},
		{ViewName: "prompt"},
		// The list of n d keeps all of its own.
		{ViewName: "dirDiff", CommandID: "ui.file-tree.toggle"},
		{ViewName: "files", CommandID: "ui.file-tree.toggle"},
	}

	kept := gateForFileComparison(bindings)

	assert.Equal(t, []*types.Binding{bindings[0], bindings[3], bindings[6], bindings[7], bindings[8]}, kept)
	assert.NotContains(t, lo.Keys(fileComparisonCommands), "diff.compare-files")
	assert.NotContains(t, lo.Keys(fileComparisonCommands), "diff.scratch")
}

// A side panel can only take the focus over a comparison from an operation that finishes during
// it, which the test driver can't stage, so the context manager is driven here.
func TestSidePanelFocusLeavesFileComparison(t *testing.T) {
	gui := newEmptyWorkspaceForTest(t)
	defer gui.g.Close()
	side := context.NewSimpleContext(context.NewBaseContext(context.NewBaseContextOpts{
		Kind: types.SIDE_CONTEXT, Key: "otherSide", View: gui.Views.Files, WindowName: "files", Focusable: true,
	}))
	content := git_commands.SideContent{Exists: true, Text: "one\n"}
	session := filediff.NewFilePairSession("/a/left", "/b/right")
	session.Show(session.Version(), filediff.Reading{
		Old:   filediff.NewDocument(content.Text),
		New:   filediff.NewDocument(content.Text),
		Files: [2]git_commands.SideContent{content, content},
	}, filediff.LineMatcher{})
	assert.True(t, session.Edit(func(editor *filediff.TextEditor) bool { return editor.Type("X") }))

	status := gui.State.Contexts.Status
	status.StartComparing(context.ScreenBeforeComparison{}, nil)
	gui.State.Contexts.Files.SetEditSession(session)
	gui.c.Context().Push(gui.State.Contexts.Normal, types.OnFocusOpts{})

	ask := func() { gui.c.Context().Push(side, types.OnFocusOpts{}) }
	answer := func(label string) {
		menu := gui.State.Contexts.Menu
		assert.Equal(t, menu.GetKey(), gui.c.Context().Current().GetKey())
		item, ok := lo.Find(menu.GetItems(), func(item *types.MenuItem) bool { return item.Label == label })
		if assert.True(t, ok) {
			assert.NoError(t, menu.OnMenuPress(item))
		}
	}
	steps := []func(){
		ask,
		func() { answer(gui.c.Tr.WorkingUnsavedCancel) },
		func() {
			assert.True(t, status.Comparing())
			assert.True(t, session.AnyModified())
			assert.Equal(t, gui.State.Contexts.Normal.GetKey(), gui.c.Context().Current().GetKey())
		},
		ask,
		func() { answer(gui.c.Tr.WorkingUnsavedDiscard) },
		func() {
			assert.False(t, status.Comparing())
			assert.Nil(t, gui.State.Contexts.Files.EditSession())
			assert.Equal(t, []types.ContextKey{"otherSide"}, lo.Map(gui.State.ContextMgr.Stack(), func(c types.Context, _ int) types.ContextKey {
				return c.GetKey()
			}))
		},
	}
	// A menu opens from the UI thread's queue, so each step queues the next behind it.
	var run func(i int)
	run = func(i int) {
		gui.g.Update(func(*gocui.Gui) error {
			if i == len(steps) {
				return gocui.ErrQuit
			}
			steps[i]()
			run(i + 1)
			return nil
		})
	}
	run(0)
	assert.ErrorIs(t, gui.g.MainLoop(), gocui.ErrQuit)
}

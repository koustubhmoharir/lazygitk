package gui

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the built-in view's comparisons of a working file are the tabs of the main view, which
// Ctrl+PageDown and Ctrl+PageUp (or t ] and t [) in the focused main view and a click on a tab move
// between. The comparison is the Files context's, kept for the session. Only a render of such a
// comparison has tabs; any other content of the main view has none, so those keys do nothing there.

// setTabsOfTask gives the view the tabs of the task it renders, and none for any other task. A folder's page
// names its tabs once its files are listed; until then the view keeps the tabs it has, so that they don't
// flicker and the keys go on working.
func setTabsOfTask(view *gocui.View, task types.UpdateTask) {
	if page, ok := task.(*types.CommitViewTask); ok && page.Folder != nil {
		view.HeaderPath = ""
		view.TabIndex = page.Folder.TabIndex
		return
	}
	fileDiff, ok := task.(*types.FileDiffTask)
	if !ok {
		view.HeaderPath = ""
		view.Tabs = nil
		view.TabIndex = 0
		return
	}
	view.HeaderPath = fileDiff.HeaderPath
	view.Tabs = fileDiff.Tabs
	view.TabIndex = fileDiff.TabIndex
}

// stepWorkingFileComparison moves the focused main view's comparison of a working file to the
// next one, or to the previous one, and reports whether it did. Nothing else is focused then, and
// the view has tabs only while it shows such a comparison.
func (gui *Gui) stepWorkingFileComparison(next bool) bool {
	if getTabbedView(gui) != gui.Views.Main || len(gui.Views.Main.Tabs) == 0 {
		return false
	}
	if next {
		gui.State.Contexts.Files.NextComparison()
	} else {
		gui.State.Contexts.Files.PreviousComparison()
	}
	return true
}

// forkTabStepDisabledReason makes the tab keys inapplicable where the focused view has no tabs, so
// that t [ and t ] are not offered there (Design.md: a key is listed only where it does something).
func (gui *Gui) forkTabStepDisabledReason() *types.DisabledReason {
	if gui.forkFocusedViewHasTabs() {
		return nil
	}
	return &types.DisabledReason{Text: gui.c.Tr.NoApplicableCommandsInThisContext, Inapplicable: true}
}

// forkFocusedViewHasTabs reports whether the tab keys have a tab to go to in the focused view: a
// working file's comparisons in the main view, or the tabs of a side pane's window.
func (gui *Gui) forkFocusedViewHasTabs() bool {
	view := getTabbedView(gui)
	if view == nil {
		return false
	}
	if view.Name() == gui.Views.Main.Name() {
		return len(view.Tabs) > 0
	}
	for _, context := range gui.State.Contexts.Flatten() {
		if context.GetViewName() == view.Name() {
			return len(gui.viewTabMap()[context.GetWindowName()]) > 0
		}
	}
	return false
}

// setWorkingFileTabClickBinding makes a click on a comparison's tab show that comparison.
func (gui *Gui) setWorkingFileTabClickBinding() {
	gui.g.SetTabClickBinding(gui.Views.Main.Name(), func(tabIndex int) error {
		gui.State.Contexts.Files.ShowComparison(git_commands.WorkingFileComparison(tabIndex))
		return nil
	})
	// Fork: a click on a tab of the diff editor leaves the editor for the focused diff of that comparison, which
	// asks about unsaved edits first, as the leave of any other view does.
	gui.g.SetTabClickBinding(gui.Views.DiffEditor.Name(), func(tabIndex int) error {
		files := gui.State.Contexts.Files
		comparison := git_commands.WorkingFileComparison(tabIndex)
		if comparison == files.Comparison() {
			return nil
		}
		files.ShowComparisonLeaving(comparison, func() {
			gui.State.ContextMgr.Push(gui.State.Contexts.Normal, types.OnFocusOpts{})
		})
		return nil
	})
}

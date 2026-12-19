package gui

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the built-in view's comparisons of a working file are the tabs of the main view, which
// Tab, Shift+Tab (in the focused main view) and a click on a tab move between. The comparison
// is the Files context's, kept for the session. Only a render of such a comparison has tabs; any
// other content of the main view has none, so its Tab and Shift+Tab keep their meaning there.

// setTabsOfTask gives the view the tabs of the task it renders, and none for any other task.
func setTabsOfTask(view *gocui.View, task types.UpdateTask) {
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

// stepWorkingFileComparisonByTab moves the focused main view's comparison of a working file to the
// next one, or to the previous one, and reports whether it did. Nothing else is focused then, and
// the view has tabs only while it shows such a comparison.
func (gui *Gui) stepWorkingFileComparisonByTab(next bool) bool {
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

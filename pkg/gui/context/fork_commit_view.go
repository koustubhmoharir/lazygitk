package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Fork: Commits, Sub-commits and Reflog show the selected commit, or range, as the built-in
// view's page of it when that view is the current renderer (see gui/fork_commit_view_task.go).
// ShowsBuiltinDiff says so to what asks it of any panel: the renderer and layout keys, Space and
// the re-rendering on a change of width.

// ShowsCommitView reports whether the main view shows the commit as the built-in view's page.
// It doesn't for a row of a rebase that is no commit, nor while diffing against a ref.
func ShowsCommitView(c types.IGuiCommon, commit *models.Commit) bool {
	return commit != nil && commit.Action != todo.UpdateRef && commit.Action != todo.Exec &&
		!c.Modes().Diffing.Active() && c.State().GetDiffRendererConfigManager().IsBuiltinSelected()
}

// ShowsBuiltinDiff reports whether the main view shows the selection in the built-in view.
func (self *LocalCommitsContext) ShowsBuiltinDiff() bool {
	return ShowsCommitView(self.ListContextTrait.c.IGuiCommon, self.GetSelected())
}

// ShowsBuiltinDiff reports whether the main view shows the selection in the built-in view.
func (self *SubCommitsContext) ShowsBuiltinDiff() bool {
	return ShowsCommitView(self.c.IGuiCommon, self.GetSelected())
}

// ShowsBuiltinDiff reports whether the main view shows the selection in the built-in view.
func (self *ReflogCommitsContext) ShowsBuiltinDiff() bool {
	return ShowsCommitView(self.ListContextTrait.c.IGuiCommon, self.GetSelected())
}

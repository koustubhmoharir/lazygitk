package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stefanhaller/git-todo-parser/todo"
)

// Fork: Commits, Sub-commits, Reflog and Stash show the selected commit, range or stash entry as the built-in
// view's page of it (see gui/fork_commit_view_task.go).
// ShowsBuiltinDiff says so to what asks it of any panel: the layout keys, Space and
// the re-rendering on a change of width.

// ShowsCommitView reports whether the main view shows the commit as the built-in view's page.
// It doesn't for a row of a rebase that is no commit.
func ShowsCommitView(commit *models.Commit) bool {
	return commit != nil && commit.Action != todo.UpdateRef && commit.Action != todo.Exec
}

// ShowsBuiltinDiff reports whether the main view shows the selection in the built-in view.
func (self *LocalCommitsContext) ShowsBuiltinDiff() bool {
	return ShowsCommitView(self.GetSelected())
}

// ShowsBuiltinDiff reports whether the main view shows the selection in the built-in view.
func (self *SubCommitsContext) ShowsBuiltinDiff() bool {
	return ShowsCommitView(self.GetSelected())
}

// ShowsBuiltinDiff reports whether the main view shows the selection in the built-in view.
func (self *ReflogCommitsContext) ShowsBuiltinDiff() bool {
	return ShowsCommitView(self.GetSelected())
}

// ShowsBuiltinDiff reports whether the main view shows the selected stash entry as the built-in view's page
// of it, which holds the entry's files (see gui/fork_commit_view_task.go).
func (self *StashContext) ShowsBuiltinDiff() bool {
	return self.GetSelected() != nil
}

// ShowsOccurrences reports whether the files of the panel show the occurrences of the text filter: the
// changed files of a commit that the Commits panel entered. The full listing and a comparison do not.
func (self *CommitFilesContext) ShowsOccurrences() bool {
	parent := self.GetParentContext()
	return parent != nil && parent.GetKey() == LOCAL_COMMITS_CONTEXT_KEY && !self.IsFullListing() && self.Comparison == nil
}

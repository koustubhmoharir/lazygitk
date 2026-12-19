package controllers

import "github.com/jesseduffield/lazygit/pkg/commands/models"

// Fork: a is in the Files panel, and during a conflict it asks how to proceed. Upstream asked
// the Commits rows whether one was conflicted. The rows are missing when a path filter hides
// the rebase commits, or when the list is stale, so the state is read from Git: the todo rows
// of the operation in progress (see helpers.MergeAndRebaseHelper.OperationTodoRows).
func (self *FilesController) isResolvingConflicts() (bool, error) {
	rows, err := self.c.Helpers().MergeAndRebase.OperationTodoRows()
	if err != nil {
		return false, err
	}
	for _, row := range rows {
		if row.Status == models.StatusConflicted {
			return true, nil
		}
	}
	return false, nil
}

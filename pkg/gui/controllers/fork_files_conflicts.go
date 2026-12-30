package controllers

import "github.com/jesseduffield/lazygit/pkg/commands/models"

// Fork: a is in the Files panel, and during a conflict it asks how to proceed. Upstream asked
// the Commits rows whether one was conflicted. The rows are missing when a path filter hides
// the rebase commits, or when the list is stale, so the state is read from Git: the todo rows
// of the operation in progress (see helpers.MergeAndRebaseHelper.OperationTodoRows).

// conflictedOperationRow returns the todo row of the operation in progress that stopped at a
// conflict, or nil when there is none.
func (self *FilesController) conflictedOperationRow() (*models.Commit, error) {
	rows, err := self.c.Helpers().MergeAndRebase.OperationTodoRows()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Status == models.StatusConflicted {
			return row, nil
		}
	}
	return nil, nil
}

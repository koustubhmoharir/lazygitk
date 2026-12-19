package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: OperationTodoRows returns the rows that an operation in progress adds to the top of the
// Commits list: its todo commits and the conflicted commit, read from .git with a fresh hash
// pool and no list (see CommitLoader.MergeRebasingCommits). The rows do not depend on the
// loaded commits, so a path filter or a stale list cannot hide them.
func (self *MergeAndRebaseHelper) OperationTodoRows() ([]*models.Commit, error) {
	return self.c.Git().Loaders.CommitLoader.MergeRebasingCommits(&utils.StringPool{}, nil)
}

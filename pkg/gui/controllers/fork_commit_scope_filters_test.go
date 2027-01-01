package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestCommitScopeNotCommitReason(t *testing.T) {
	tr := common.NewDummyCommon().Tr

	// Nothing selected: the list is empty, or the cursor row has no commit.
	assert.Equal(t, tr.NoCommitsSelected, commitScopeNotCommitReason(tr, nil))
	assert.Equal(t, tr.NoCommitsSelected, commitScopeNotCommitReason(tr, []string{""}))
	// A selected line is not a commit, such as a line of a rebase todo.
	assert.Equal(t, tr.CommitScopeNotCommit, commitScopeNotCommitReason(tr, []string{"abc1234"}))
}

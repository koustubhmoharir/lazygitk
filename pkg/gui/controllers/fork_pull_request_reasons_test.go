package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// The reasons that a pull request command is disabled name the branch, or the commit, that
// causes them.
func TestPullRequestReasonsNameTheBranch(t *testing.T) {
	c := &ControllerCommon{HelperCommon: &helpers.HelperCommon{Common: common.NewDummyCommon()}}
	branches := &BranchesController{c: c}
	mainView := &MainViewController{c: c}

	tracked := &models.Branch{Name: "main", UpstreamRemote: "origin", UpstreamBranch: "refs/heads/main"}
	untracked := &models.Branch{Name: "feature"}

	assert.Nil(t, branches.branchTracksRemote(tracked))
	assert.Equal(t, "feature doesn't track a remote branch. Push it first.", branches.branchTracksRemote(untracked).Text)

	// A command on two branches names the first one that does not track a remote branch.
	assert.Equal(t, "feature doesn't track a remote branch. Push it first.",
		firstDisabledReason(branches.branchTracksRemote(untracked), branches.branchTracksRemote(tracked)).Text)
	assert.Equal(t, "feature doesn't track a remote branch. Push it first.",
		firstDisabledReason(nil, branches.branchTracksRemote(untracked)).Text)
	assert.Nil(t, firstDisabledReason(nil, branches.branchTracksRemote(tracked)))

	pool := &utils.StringPool{}
	pushed := models.NewCommit(pool, models.NewCommitOpts{Hash: "0123456789abcdef0123456789abcdef01234567", Status: models.StatusPushed})
	unpushed := models.NewCommit(pool, models.NewCommitOpts{Hash: "89abcdef0123456789abcdef0123456789abcdef", Status: models.StatusUnpushed})
	assert.Nil(t, mainView.commitsOutsidePullRequestDisabledReason("feature", []*models.Commit{pushed}))
	assert.Equal(t, utils.ShortHash(unpushed.Hash())+" is not in the pull request of feature.",
		mainView.commitsOutsidePullRequestDisabledReason("feature", []*models.Commit{unpushed}).Text)
	assert.Equal(t, "Not all of these commits are in the pull request of feature.",
		mainView.commitsOutsidePullRequestDisabledReason("feature", []*models.Commit{pushed, unpushed}).Text)
}

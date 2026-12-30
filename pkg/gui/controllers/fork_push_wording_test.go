package controllers

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/stretchr/testify/assert"
)

// Updating a branch brings in the missing commits only when it tracks the branch it is pushed to, so
// only then do the messages suggest it.
func TestBranchSyncPushSuggestsUpdateOnlyForTrackedDestination(t *testing.T) {
	c := &ControllerCommon{HelperCommon: &helpers.HelperCommon{Common: &common.Common{Tr: i18n.EnglishTranslationSet()}}}
	for _, tc := range []struct {
		name, upstreamRemote, upstreamRef, want string
	}{
		{"tracked", "origin", "refs/heads/topic", "origin/topic has commits that topic doesn't have. Update topic first, or force push."},
		{"other remote", "upstream", "refs/heads/topic", "origin/topic has commits that topic doesn't have. Merge them first, or force push."},
		{"other branch", "origin", "refs/heads/main", "origin/topic has commits that topic doesn't have. Merge them first, or force push."},
		{"nothing tracked", "", "", "origin/topic has commits that topic doesn't have. Merge them first, or force push."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			flow := &branchSyncPushFlow{
				target: &branchSyncTarget{c: c},
				info:   git_commands.BranchSyncInfo{Name: "topic", UpstreamRemote: tc.upstreamRemote, UpstreamRef: tc.upstreamRef},
				opts:   git_commands.BranchPushOptions{Remote: "origin", DestinationRef: "refs/heads/topic"},
			}
			assert.Equal(t, tc.want, flow.divergedText("origin/topic"))
		})
	}
}

func TestBranchSyncPushRejectionKeepsGitsError(t *testing.T) {
	c := &ControllerCommon{HelperCommon: &helpers.HelperCommon{Common: &common.Common{Tr: i18n.EnglishTranslationSet()}}}
	flow := &branchSyncPushFlow{target: &branchSyncTarget{c: c}}
	assert.NoError(t, flow.explainRejectedPush(git_commands.BranchPushPlan{}, nil))

	gitError := errors.New(pushRejectedUnfetched)
	explained := flow.explainRejectedPush(git_commands.BranchPushPlan{}, gitError)
	assert.ErrorIs(t, explained, gitError)
	assert.Contains(t, explained.Error(), "was not pushed, because the remote branch has commits that you haven't fetched.")

	unrelated := errors.New("fatal: unable to access")
	assert.Equal(t, unrelated, flow.explainRejectedPush(git_commands.BranchPushPlan{}, unrelated))
}

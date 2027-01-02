package controllers

import (
	"errors"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

func TestCommitLabelNamesHashAndSubject(t *testing.T) {
	assert.Equal(t, "01234567 fix the thing", promptmark.Strip(commitLabel("0123456789abcdef", "fix the thing")))
	assert.Equal(t, "01234567", promptmark.Strip(commitLabel("0123456789abcdef", "")))
}

func TestPullMethodWordFollowsTheMethod(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	assert.Equal(t, tr.BranchSyncMethodFastForward, pullMethodWord(tr, git_commands.PullIntegrationFastForwardOnly))
	assert.Equal(t, tr.BranchSyncMethodRebase, pullMethodWord(tr, git_commands.PullIntegrationRebase))
	assert.Equal(t, tr.BranchSyncMethodRebase, pullMethodWord(tr, git_commands.PullIntegrationRebaseMerges))
	assert.Equal(t, tr.BranchSyncMethodRebase, pullMethodWord(tr, git_commands.PullIntegrationRebaseInteractive))
	assert.Equal(t, tr.BranchSyncMethodMerge, pullMethodWord(tr, git_commands.PullIntegrationMergeNoFF))
	assert.Equal(t, tr.BranchSyncMethodMerge, pullMethodWord(tr, git_commands.PullIntegrationConfiguredMerge))
}

func TestCurrentStoppedErrorListsWhatWasUpdated(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	cause := errors.New("boom")
	assert.Equal(t, "The update of main stopped.\n\nboom", currentStoppedError(tr, "main", nil, cause).Error())
	assert.Equal(t, "The update of main stopped.\n\nAlready updated: a, b.\n\nboom",
		currentStoppedError(tr, "main", []string{"a", "b"}, cause).Error())
}

func TestStackStoppedErrorSaysWhatElseWasNotUpdated(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	cause := errors.New("boom")
	assert.Equal(t, "b could not be updated, so the branches after it were not either.\n\nboom",
		stackStoppedError(tr, "b", false, nil, cause).Error())
	assert.Equal(t, "b could not be updated, so the branches after it were not either. Already updated: a.\n\nboom",
		stackStoppedError(tr, "b", false, []string{"a"}, cause).Error())
	assert.Equal(t, "b could not be updated. Already updated: a.\n\nboom",
		stackStoppedError(tr, "b", true, []string{"a"}, cause).Error())
	assert.Equal(t, cause, withUpdatedBranches(tr, nil, cause))
}

func TestFetchedBranchPromptNamesTheRemote(t *testing.T) {
	tr := i18n.EnglishTranslationSet()
	flow := &branchSyncUpdateFlow{target: &branchSyncTarget{c: &ControllerCommon{HelperCommon: &helpers.HelperCommon{Common: common.NewDummyCommon()}}}}
	assert.Equal(t, tr.BranchSyncFetchedBranchPrompt, flow.fetchedBranchPrompt())
	flow.options.Remote = "."
	assert.Equal(t, tr.BranchSyncLocalSourcePrompt, flow.fetchedBranchPrompt())
	flow.options.Remote = "origin"
	assert.Equal(t, "Branch on origin to fetch:", flow.fetchedBranchPrompt())
}

func TestUpstreamNameIsRemoteAndBranch(t *testing.T) {
	flow := &branchSyncUpdateFlow{options: git_commands.BranchFetchOptions{
		Remote: "origin", RemoteRef: "refs/heads/topic", TrackingRef: "refs/cache/review/topic",
	}}
	assert.Equal(t, "origin/topic", flow.upstreamName())
	flow.options.Remote = "."
	flow.options.RemoteRef = "refs/heads/main"
	assert.Equal(t, "main", flow.upstreamName())
}

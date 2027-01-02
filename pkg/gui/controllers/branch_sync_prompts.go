package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// commitLabel names a commit in a prompt by its short hash and its subject.
func commitLabel(oid, subject string) string {
	label := promptmark.Hash(utils.ShortHash(oid))
	if subject != "" {
		label += " " + presentation.CommitSubject(subject)
	}
	return label
}

// fetchReviewPrompt is the question before a fetch of a tracking branch.
func fetchReviewPrompt(tr *i18n.TranslationSet, plan git_commands.BranchFetchPlan) string {
	opts := plan.Options()
	return fmt.Sprintf(tr.BranchSyncFetchReviewPrompt, trackedBranch(opts.RemoteRef), opts.Remote,
		strings.TrimPrefix(opts.TrackingRef, "refs/remotes/"), plan.Name())
}

// fastForwardPrompt says where a fast-forward moves the branch.
func fastForwardPrompt(tr *i18n.TranslationSet, plan git_commands.BranchFastForwardPlan) string {
	return fmt.Sprintf(tr.BranchSyncUpdateReviewPrompt, utils.ShortHash(plan.OldOID()), commitLabel(plan.TargetOID(), plan.TargetSubject()))
}

// pullMethodWord is the word for the way a current-branch pull updates the branch.
func pullMethodWord(tr *i18n.TranslationSet, method git_commands.PullIntegrationMethod) string {
	switch method {
	case git_commands.PullIntegrationFastForwardOnly:
		return tr.BranchSyncMethodFastForward
	case git_commands.PullIntegrationRebase, git_commands.PullIntegrationRebaseMerges, git_commands.PullIntegrationRebaseInteractive:
		return tr.BranchSyncMethodRebase
	default:
		return tr.BranchSyncMethodMerge
	}
}

// stackStoppedError says that the fast-forward of a branch stopped the batch, and
// which branches were already updated before it. last is set when no branch of the
// batch comes after it.
func stackStoppedError(tr *i18n.TranslationSet, name string, last bool, updated []string, err error) error {
	format := tr.BranchSyncStackUpdateStopped
	if last {
		format = tr.BranchSyncStackUpdateStoppedLast
	}
	message := fmt.Sprintf(format, name)
	if len(updated) > 0 {
		message += " " + fmt.Sprintf(tr.BranchSyncStackUpdateUpdated, strings.Join(updated, ", "))
	}
	return fmt.Errorf("%s\n\n%w", message, err)
}

// withUpdatedBranches adds the branches that were already updated to an error that
// is not about one of them.
func withUpdatedBranches(tr *i18n.TranslationSet, updated []string, err error) error {
	if len(updated) == 0 {
		return err
	}
	return fmt.Errorf("%s\n\n%w", fmt.Sprintf(tr.BranchSyncStackUpdateUpdated, strings.Join(updated, ", ")), err)
}

// currentStoppedError says that the current branch's update stopped, and which
// branches were already updated before it.
func currentStoppedError(tr *i18n.TranslationSet, name string, updated []string, err error) error {
	return fmt.Errorf("%s\n\n%w", fmt.Sprintf(tr.BranchSyncStackUpdateCurrentStopped, name), withUpdatedBranches(tr, updated, err))
}

// fetchedBranchPrompt titles the input of the branch to take the changes from.
func (flow *branchSyncUpdateFlow) fetchedBranchPrompt() string {
	switch tr := flow.target.c.Tr; flow.options.Remote {
	case "":
		return tr.BranchSyncFetchedBranchPrompt
	case ".":
		return tr.BranchSyncLocalSourcePrompt
	default:
		return fmt.Sprintf(tr.BranchSyncUpstreamBranchPrompt, flow.options.Remote)
	}
}

// upstreamName is the branch that the pull compares with, as the user names it:
// remote/branch, or just the branch when the remote is ".". Unlike trackedName it
// is never the cache ref that a fetch stores the branch in.
func (flow *branchSyncUpdateFlow) upstreamName() string {
	if flow.options.Remote == "." {
		return trackedBranch(flow.options.RemoteRef)
	}
	return flow.options.Remote + "/" + trackedBranch(flow.options.RemoteRef)
}

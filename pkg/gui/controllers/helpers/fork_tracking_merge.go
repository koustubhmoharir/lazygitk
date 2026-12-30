package helpers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// MergeFetchedTracking captures locally available tracking refs without fetching.
func MergeFetchedTracking(c *HelperCommon, branchRef string) error {
	return MergeFetchedTrackingAt(c, branchRef, "")
}

// MergeFetchedTrackingAt also pins HEAD to the selected commit when supplied.
func MergeFetchedTrackingAt(c *HelperCommon, branchRef, headOID string) error {
	config := c.UserConfig().Git
	repository := captureActionRepository(c)
	return c.WithWaitingStatus(fmt.Sprintf(c.Tr.BranchActionCheckingStatus, ShortBranchName(branchRef)), func(gocui.Task) error {
		if err := repository.checkMergeRepository(); err != nil {
			return err
		}
		candidates, err := repository.git.Sync.TrackingRebaseCandidates(strings.TrimPrefix(branchRef, "refs/heads/"))
		if err != nil {
			return err
		}
		flows := make([]*capturedMergeFlow, 0, len(candidates))
		for _, candidate := range candidates {
			flow := &capturedMergeFlow{repository: repository, squashMessage: config.Merging.SquashMergeMessage, skipHookPrefix: config.SkipHookPrefix, signOff: config.Commit.SignOff, applicationArgs: config.Merging.Args}
			target, err := flow.captureTarget(candidate.Ref)
			if err != nil {
				return err
			}
			if target.HeadRef() != branchRef || (headOID != "" && target.HeadOID() != headOID) {
				return git_commands.ErrBranchActionChanged
			}
			flow.review, err = repository.git.Branch.PrepareBranchActionMergeReview(target, flow.applicationArgs)
			if err != nil {
				return err
			}
			comparison, err := repository.git.Sync.InspectForkUpdateComparison(target.HeadOID(), target.SourceOID())
			if err != nil {
				return err
			}
			flow.trackingComparison = &comparison
			flows = append(flows, flow)
		}
		if len(flows) == 0 {
			return fmt.Errorf(c.Tr.BranchActionMergeNoTrackingBranch, ShortBranchName(branchRef))
		}
		c.OnUIThread(func() error {
			if err := repository.checkMergeRepository(); err != nil {
				return err
			}
			if len(flows) == 1 {
				return flows[0].menu()
			}
			items := make([]*types.MenuItem, 0, len(flows))
			for i, flow := range flows {
				label := ShortBranchName(candidates[i].Ref)
				if candidates[i].Upstream {
					label = fmt.Sprintf(c.Tr.BranchActionMergeTrackingChoice, label)
				}
				items = append(items, &types.MenuItem{CommandID: "branch.merge.tracking-source", Verb: "merge", Label: label, OpensMenu: true, OnPress: flow.menu})
			}
			return c.Menu(types.CreateMenuOptions{Title: fmt.Sprintf(c.Tr.BranchActionMergeTrackingTitle, ShortBranchName(branchRef)), Items: items, OnCancel: repository.checkMergeRepository})
		})
		return nil
	})
}

// TrackingPrompt describes a branch and the commit it tracks, with how far
// apart they are. The branch need not be checked out.
func TrackingPrompt(tr *i18n.TranslationSet, name, current, ref, tracking string, c git_commands.ForkUpdateComparison) string {
	subject := func(s string) string { return utils.TruncateWithEllipsis(presentation.MergeSafe(s), 60) }
	return fmt.Sprintf(tr.ForkTrackingPrompt,
		promptmark.Branch(name), promptmark.Hash(current[:min(8, len(current))]), subject(c.CurrentSubject),
		promptmark.RefAs(ref, ShortBranchName(ref)), promptmark.Hash(tracking[:min(8, len(tracking))]), subject(c.TrackingSubject), c.Ahead, c.Behind)
}

// TrackingStatus says that a branch needs no update from the commit it tracks.
func TrackingStatus(tr *i18n.TranslationSet, c git_commands.ForkUpdateComparison) string {
	if c.Ahead > 0 {
		return fmt.Sprintf(tr.ForkTrackingAhead, c.Ahead)
	}
	return tr.ForkTrackingUpToDate
}

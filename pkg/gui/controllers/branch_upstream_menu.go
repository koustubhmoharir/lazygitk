package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type capturedUpstreamMenu struct {
	controller      *BranchesController
	target          *branchSyncTarget
	branchContext   types.Context
	branch          *models.Branch
	info            git_commands.BranchSyncInfo
	upstreamRef     string
	upstreamOID     string
	upstreamMissing bool
	// upstreamWithoutCopy is set when the configured tracking branch has no ref in this repository.
	upstreamWithoutCopy bool
	upstreamDisabled    *types.DisabledReason
	baseBranch          string
	upstreamFlow        *branchUpstreamFlow
}

// showCapturedUpstreamOptions resolves branch-dependent menu data before the
// menu opens. Callbacks retain the branch and repository captured at entry.
func (self *BranchesController) showCapturedUpstreamOptions(name string) error {
	target := newBranchSyncTarget(self.c, branchSyncSource{name: name, selected: true})
	captured := &capturedUpstreamMenu{
		controller: self, target: target, branchContext: self.context(),
		upstreamFlow: newBranchUpstreamFlow(self.c, name),
	}
	mainBranches := self.c.Model().MainBranches
	if err := target.checkRepository(); err != nil {
		return err
	}
	return self.c.WithWaitingStatus(fmt.Sprintf(self.c.Tr.BranchSyncReadingTracking, name), func(gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		info, err := target.git.Sync.InspectBranchSync(name)
		if err != nil {
			return err
		}
		captured.info = info
		captured.branch = &models.Branch{
			Name: info.Name, CommitHash: info.OID, Head: info.HeadRef == info.FullRef,
			UpstreamRemote: info.UpstreamRemote,
			UpstreamBranch: strings.TrimPrefix(info.UpstreamRef, "refs/heads/"),
		}
		captured.upstreamRef = info.UpstreamTrackingRef
		if captured.upstreamRef == "" {
			captured.upstreamDisabled = &types.DisabledReason{Text: fmt.Sprintf(self.c.Tr.BranchTrackingNoneReason, name)}
			withoutCopy, err := trackingWithoutCopy(target, info)
			if err != nil {
				return err
			}
			if withoutCopy != "" {
				captured.upstreamWithoutCopy = true
				captured.upstreamDisabled.Text = name + " " + withoutCopy + "."
			}
		} else {
			captured.upstreamOID, err = target.git.Branch.ResolveBranchActionCommit(captured.upstreamRef)
			if errors.Is(err, git_commands.ErrBranchActionChanged) {
				// The configured tracking branch is not in this repository, so it can
				// be repaired by fetching, or by changing or stopping the tracking.
				captured.upstreamMissing = true
				captured.upstreamDisabled = &types.DisabledReason{Text: fmt.Sprintf(self.c.Tr.BranchTrackingMissing, helpers.ShortBranchName(captured.upstreamRef))}
			} else if err != nil {
				// Preserve native failures on dependent choices without hiding the
				// tracking branch repair actions.
				captured.upstreamDisabled = &types.DisabledReason{Text: err.Error()}
			}
		}
		if mainBranches != nil {
			captured.baseBranch, err = target.git.Loaders.BranchLoader.GetBaseBranch(captured.branch, mainBranches)
			if err != nil {
				return err
			}
		}
		if err := target.checkRepository(); err != nil {
			return err
		}
		target.c.OnUIThread(func() error {
			if err := target.checkRepository(); err != nil {
				return err
			}
			return captured.menu()
		})
		return nil
	})
}

func (captured *capturedUpstreamMenu) checkRepository() error {
	return captured.target.checkRepository()
}

func (captured *capturedUpstreamMenu) menu() error {
	if err := captured.checkRepository(); err != nil {
		return err
	}
	c := captured.controller.c
	info, branch := captured.info, captured.branch
	tracked := captured.upstreamRef != ""
	// Fork: the tracking ref's label is marked with its role (promptmark.RefAs). Only the menu labels use it.
	var trackingLabel, trackingMenuLabel string
	if tracked {
		trackingLabel = helpers.ShortBranchName(captured.upstreamRef)
		trackingMenuLabel = promptmark.RefAs(captured.upstreamRef, trackingLabel)
	}
	var prompt string
	switch {
	case captured.upstreamWithoutCopy:
		prompt = captured.upstreamDisabled.Text
	case !tracked:
		prompt = fmt.Sprintf(c.Tr.BranchTrackingPromptNone, info.Name)
	case captured.upstreamMissing:
		prompt = fmt.Sprintf(c.Tr.BranchTrackingPromptMissing, info.Name, trackingMenuLabel)
	case captured.upstreamOID != "":
		prompt = fmt.Sprintf(c.Tr.BranchTrackingPromptTracks, info.Name, trackingMenuLabel)
	case captured.upstreamDisabled != nil:
		// Git's own error for the tracking ref, which the menu shows as it is.
		prompt = captured.upstreamDisabled.Text
	}

	baseLabel := captured.baseBranch
	var baseDisabled *types.DisabledReason
	if baseLabel == "" {
		baseDisabled = &types.DisabledReason{Text: c.Tr.CouldNotDetermineBaseBranch}
	}
	baseMenuLabel := ""
	if baseDisabled == nil {
		baseMenuLabel = promptmark.RefAs(captured.baseBranch, helpers.ShortBranchName(baseLabel))
	}
	viewBaseLabel := c.Tr.BranchTrackingViewBaseNone
	if baseDisabled == nil {
		viewBaseLabel = fmt.Sprintf(c.Tr.BranchTrackingViewBase, baseMenuLabel)
	}
	viewUpstreamLabel := c.Tr.BranchTrackingViewUpstreamNone
	if tracked {
		viewUpstreamLabel = fmt.Sprintf(c.Tr.BranchTrackingViewUpstream, trackingMenuLabel)
	}
	viewUpstream := &types.MenuItem{
		CommandID: "branch.view-upstream-divergence", Verb: "view-divergence",
		LabelColumns: []string{viewUpstreamLabel}, DisabledReason: captured.upstreamDisabled,
		OnPress: func() error {
			if err := captured.checkRepository(); err != nil {
				return err
			}
			return c.Helpers().SubCommits.ViewSubCommits(helpers.ViewSubCommitsOpts{
				Ref: branch, TitleRef: fmt.Sprintf("%s <-> %s", branch.RefName(), trackingLabel),
				RefToShowDivergenceFrom: captured.upstreamRef, Context: captured.branchContext, ShowBranchHeads: false,
			})
		},
	}
	viewBase := &types.MenuItem{
		CommandID: "branch.view-base-divergence", Verb: "view-divergence",
		LabelColumns: []string{viewBaseLabel}, Keys: menuKey('b'), DisabledReason: baseDisabled,
		OnPress: func() error {
			if err := captured.checkRepository(); err != nil {
				return err
			}
			return c.Helpers().SubCommits.ViewSubCommits(helpers.ViewSubCommitsOpts{
				Ref: branch, TitleRef: fmt.Sprintf("%s <-> %s", branch.RefName(), helpers.ShortBranchName(baseLabel)),
				RefToShowDivergenceFrom: captured.baseBranch, Context: captured.branchContext, ShowBranchHeads: false,
			})
		},
	}
	unsetLabel := c.Tr.BranchTrackingStopNone
	if tracked {
		unsetLabel = fmt.Sprintf(c.Tr.BranchTrackingStop, trackingMenuLabel)
	}
	unsetUpstream := &types.MenuItem{
		CommandID: "branch.unset-upstream", Verb: "unset-upstream",
		LabelColumns: []string{unsetLabel}, Keys: menuKey('u'), OnPress: captured.upstreamFlow.unset,
	}
	// Stop tracking stays available for a configured tracking branch that is not
	// in this repository; its reason is only for no configuration.
	if (info.UpstreamRemote == "" || info.UpstreamRef == "") && !captured.upstreamWithoutCopy {
		unsetUpstream.DisabledReason = &types.DisabledReason{Text: fmt.Sprintf(c.Tr.BranchTrackingNoneReason, info.Name)}
	}
	setLabel := c.Tr.BranchTrackingSetNone
	if tracked || unsetUpstream.DisabledReason == nil {
		setLabel = c.Tr.BranchTrackingChange
	}
	setUpstream := &types.MenuItem{
		CommandID: "branch.set-upstream", Verb: "set-upstream",
		LabelColumns: []string{setLabel}, Keys: menuKey('s'), OnPress: captured.upstreamFlow.set,
	}
	// The reset and the rebase act on the current branch, which is not the selected
	// one unless they are the same; the tooltip says so then.
	resetLabel := c.Tr.BranchTrackingResetNone
	if tracked {
		resetLabel = fmt.Sprintf(c.Tr.BranchTrackingReset, trackingMenuLabel)
	}
	rebaseLabel := c.Tr.BranchTrackingRebaseNone
	if tracked {
		rebaseLabel = fmt.Sprintf(c.Tr.BranchTrackingRebase, trackingMenuLabel)
	}
	var resetTooltip, rebaseTooltip string
	if !branch.Head {
		resetTooltip = fmt.Sprintf(c.Tr.BranchTrackingResetTooltip, info.Name)
		rebaseTooltip = fmt.Sprintf(c.Tr.BranchTrackingRebaseTooltip, info.Name)
	}
	resetUpstream := &types.MenuItem{
		CommandID: "branch.reset-selected-upstream-menu", Verb: "reset", LabelColumns: []string{resetLabel},
		OpensMenu: true, Tooltip: resetTooltip, Keys: menuKey('g'), DisabledReason: captured.upstreamDisabled,
		OnPress: func() error {
			return captured.review(func() error {
				return helpers.ResetCurrentToCapturedSource(c.HelperCommon, trackingLabel, captured.upstreamRef)
			})
		},
	}
	rebaseUpstream := &types.MenuItem{
		CommandID: "branch.rebase-current-onto-selected-upstream", Verb: "rebase", LabelColumns: []string{rebaseLabel},
		OpensMenu: true, Tooltip: rebaseTooltip, Keys: menuKey('r'), DisabledReason: captured.upstreamDisabled,
		OnPress: func() error {
			return captured.review(func() error { return c.Helpers().MergeAndRebase.RebaseOntoRef(captured.upstreamRef) })
		},
	}
	return c.Menu(types.CreateMenuOptions{
		Title: fmt.Sprintf(c.Tr.BranchTrackingMenuTitle, info.Name), Prompt: prompt,
		Items:    []*types.MenuItem{viewUpstream, viewBase, unsetUpstream, setUpstream, resetUpstream, rebaseUpstream},
		OnCancel: captured.checkRepository,
	})
}

// Reinspect exact source, checked-out HEAD, tracking ref and upstream OID
// before opening either mutating submenu.
func (captured *capturedUpstreamMenu) review(open func() error) error {
	if err := captured.checkRepository(); err != nil {
		return err
	}
	target := captured.target
	return target.c.WithWaitingStatus(fmt.Sprintf(target.c.Tr.BranchSyncCheckingBranch, captured.info.Name), func(gocui.Task) error {
		if err := captured.checkRepository(); err != nil {
			return err
		}
		fresh, err := target.git.Sync.InspectBranchSync(captured.info.Name)
		if err != nil {
			return err
		}
		if fresh.OID != captured.info.OID || fresh.HeadRef != captured.info.HeadRef || fresh.HeadOID != captured.info.HeadOID || fresh.UpstreamTrackingRef != captured.upstreamRef || captured.upstreamRef == "" {
			return git_commands.ErrBranchActionChanged
		}
		freshOID, err := target.git.Branch.ResolveBranchActionCommit(captured.upstreamRef)
		if err != nil {
			return err
		}
		if freshOID != captured.upstreamOID {
			return git_commands.ErrBranchActionChanged
		}
		target.c.OnUIThread(func() error {
			if err := captured.checkRepository(); err != nil {
				return err
			}
			return open()
		})
		return nil
	})
}

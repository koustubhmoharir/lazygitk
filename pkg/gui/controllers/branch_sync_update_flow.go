package controllers

import (
	"errors"
	"fmt"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

type branchSyncUpdateFlow struct {
	target  *branchSyncTarget
	info    git_commands.BranchSyncInfo
	options git_commands.BranchFetchOptions
	fetch   *git_commands.BranchFetchPlan
	update  *git_commands.BranchFastForwardPlan
	// currentMode is fixed when the inspected target is routed. In particular,
	// a later HEAD change must never promote an off-branch flow to current pull.
	currentMode bool
	quickUpdate bool
	collector   *branchSyncUpdateCollector
	stackChoice func() error
}

// updateBranchSource is an additive controller entry point for direct callers
// and focused tests. Default binding integration is owned by the caller.
func (self *SyncController) updateBranchSource(source branchSyncSource) error {
	target := newBranchSyncTarget(self.c, source)
	target.action = branchSyncActionUpdate
	return target.inspect(func(info git_commands.BranchSyncInfo) error {
		// An explicitly selected current branch is still the current checkout.
		// This prototype only moves refs that are off this worktree.
		if info.HeadRef == info.FullRef {
			return fmt.Errorf(self.c.Tr.BranchSyncOffBranchOnly, source.name)
		}
		flow := &branchSyncUpdateFlow{target: target, info: info, options: branchSyncUpdateDefaults(info)}
		return flow.menu()
	})
}

func branchSyncUpdateDefaults(info git_commands.BranchSyncInfo) git_commands.BranchFetchOptions {
	options := git_commands.BranchFetchOptions{Remote: info.UpstreamRemote, RemoteRef: info.UpstreamRef, TrackingRef: info.UpstreamTrackingRef}
	if options.RemoteRef == "" {
		options.RemoteRef = info.FullRef
	}
	if looksLikeBranchSyncRemoteURL(options.Remote) {
		options.Remote = ""
	}
	return options
}

func (flow *branchSyncUpdateFlow) menu() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	tr := flow.target.c.Tr
	fetchLabel := tr.BranchSyncFetchForReview
	if flow.options.Remote == "." {
		fetchLabel = tr.BranchSyncReviewLocalUpdate
	}
	items := []*types.MenuItem{
		{CommandID: flow.menuID("fetch"), Verb: "fetch", Label: fetchLabel, OnPress: flow.beginFetch},
		{CommandID: flow.menuID("remote"), Verb: "configure-fetch", Label: tr.BranchSyncPullChooseRemote, OpensMenu: true, OnPress: flow.promptRemote},
		{CommandID: flow.menuID("upstream"), Verb: "configure-fetch", Label: tr.BranchSyncChooseUpstreamBranch, OpensMenu: true, OnPress: flow.promptUpstream},
		{CommandID: flow.menuID("tracking"), Verb: "configure-fetch", Label: tr.BranchSyncChooseTrackingRef, OpensMenu: true, OnPress: flow.promptTrackingRef},
	}
	if flow.stackChoice != nil {
		items = append(items, &types.MenuItem{CommandID: flow.menuID("stack"), Verb: "update-stack", Label: tr.BranchSyncStackUpdateChoice, OpensMenu: true, OnPress: flow.stackChoice})
	}
	return flow.target.c.Menu(types.CreateMenuOptions{Title: fmt.Sprintf(tr.BranchSyncPullFromTitle, flow.info.Name), Prompt: flow.summary(), Items: items, OnCancel: flow.target.checkRepository})
}

func (flow *branchSyncUpdateFlow) menuID(leaf string) string {
	if flow.currentMode {
		return "branch.pull-current." + leaf
	}
	return "branch.update-selected." + leaf
}

// summary says where the pull takes the branch from, and what happens next. It
// names nothing until a remote and a branch are chosen.
func (flow *branchSyncUpdateFlow) summary() string {
	tr := flow.target.c.Tr
	remoteBranch := trackedBranch(flow.options.RemoteRef)
	switch {
	case flow.options.Remote == "" || flow.options.RemoteRef == "" || (flow.options.Remote != "." && flow.options.TrackingRef == ""):
		return flow.collectionContext() + tr.BranchSyncPullNothingChosen
	case flow.options.Remote == ".":
		return flow.collectionContext() + fmt.Sprintf(tr.BranchSyncPullLocalSummary, flow.info.Name, remoteBranch)
	}
	then := fmt.Sprintf(tr.BranchSyncPullThenOff, flow.info.Name)
	if flow.currentMode {
		then = fmt.Sprintf(tr.BranchSyncPullThenCurrent, flow.info.Name)
	}
	return flow.collectionContext() + fmt.Sprintf(tr.BranchSyncPullFetchSummary, remoteBranch, flow.options.Remote, flow.trackedName(), then)
}

// Fork: Escape on a prompt or review opened from this flow's menu steps back to
// that menu instead of cancelling the whole flow. Batch collection keeps the
// plain close because its menus are owned by the batch; the menu's own Escape
// still cancels.
func (flow *branchSyncUpdateFlow) backToMenu() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.collector != nil {
		return nil
	}
	return flow.menu()
}

func (flow *branchSyncUpdateFlow) promptRemote() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return forkRemotePicker(flow.target.c, flow.target.c.Tr.BranchSyncChooseRemote, flow.options.Remote, true, flow.backToMenu, func(value string) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		if value != flow.options.Remote {
			flow.options.TrackingRef = ""
		}
		flow.options.Remote = value
		return flow.menu()
	})
}

func (flow *branchSyncUpdateFlow) promptUpstream() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	flow.target.c.Prompt(types.PromptOpts{Title: flow.fetchedBranchPrompt(), InitialContent: flow.options.RemoteRef, PreserveWhitespace: true, AllowEditSuggestion: true, HandleClose: flow.backToMenu, HandleConfirm: func(value string) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		if !strings.HasPrefix(value, "refs/heads/") {
			value = "refs/heads/" + value
		}
		if value != flow.options.RemoteRef {
			flow.options.TrackingRef = ""
		}
		flow.options.RemoteRef = value
		return flow.menu()
	}})
	return nil
}

func (flow *branchSyncUpdateFlow) promptTrackingRef() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	flow.target.c.Prompt(types.PromptOpts{Title: flow.target.c.Tr.BranchSyncTrackingRefPrompt, InitialContent: flow.options.TrackingRef, PreserveWhitespace: true, AllowEditSuggestion: true, HandleClose: flow.backToMenu, HandleConfirm: func(value string) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		flow.options.TrackingRef = value
		return flow.menu()
	}})
	return nil
}

func (flow *branchSyncUpdateFlow) beginFetch() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.options.Remote == "" {
		return flow.promptRemote()
	}
	if flow.options.RemoteRef == "" {
		return flow.promptUpstream()
	}
	if flow.options.Remote == "." {
		return flow.prepareLocalUpdate()
	}
	if flow.options.TrackingRef == "" {
		return flow.promptTrackingRef()
	}
	return flow.prepareFetch()
}

func (flow *branchSyncUpdateFlow) prepareOffBranchLocalUpdate() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	name, sourceOID, upstreamRef := flow.info.Name, flow.info.OID, flow.options.RemoteRef
	return flow.waitInspect(fmt.Sprintf(flow.target.c.Tr.ForkUpdateComparing, name, flow.trackedName()), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		plan, err := flow.target.git.Sync.PrepareLocalBranchUpdate(name, sourceOID, upstreamRef)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		err = helpers.BranchReservedRefusal(flow.target.c.HelperCommon, "fast-forward", err)
		if errors.Is(err, git_commands.ErrBranchSyncDiverged) {
			if flow.quickUpdate {
				comparison, inspectErr := flow.target.git.Sync.InspectUpstreamFastForward(name)
				if inspectErr != nil {
					return inspectErr
				}
				if comparison.Info.OID != sourceOID || comparison.Info.UpstreamTrackingRef != upstreamRef {
					return flow.changedError()
				}
				flow.target.c.OnUIThread(func() error { return flow.quickOffBranchDiverged(name, sourceOID, comparison.UpstreamOID) })
				return nil
			}
			flow.target.c.OnUIThread(func() error { return flow.showDiverged(name) })
			return nil
		}
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			flow.update = &plan
			if flow.quickUpdate {
				return flow.quickReviewOffBranch(plan)
			}
			return flow.reviewUpdate()
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) prepareOffBranchFetch() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	name, sourceOID, options := flow.info.Name, flow.info.OID, flow.options
	return flow.waitInspect(flow.preparingFetchMessage(), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		plan, err := flow.target.git.Sync.PrepareBranchFetch(name, sourceOID, options)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			flow.fetch = &plan
			if flow.quickUpdate {
				return flow.executeFetch(plan)
			}
			return flow.reviewFetch()
		})
		return nil
	})
}

// showDiverged says that the branch cannot be fast-forwarded. As an alert, unless
// it is a step of the batch, whose menu is the one that shows it.
func (flow *branchSyncUpdateFlow) showDiverged(name string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	tr := flow.target.c.Tr
	title := fmt.Sprintf(tr.BranchSyncDivergedTitle, name)
	prompt := fmt.Sprintf(tr.BranchSyncUpdateDiverged, flow.upstreamName())
	if flow.collector == nil {
		flow.target.c.Alert(title, prompt)
		return nil
	}
	return flow.target.c.Menu(types.CreateMenuOptions{
		Title:    title,
		Prompt:   flow.collectionContext() + prompt,
		Items:    []*types.MenuItem{{CommandID: flow.menuID("diverged-cancel"), Verb: "cancel", Label: flow.target.c.Tr.Cancel, OnPress: flow.target.checkRepository}},
		OnCancel: flow.target.checkRepository,
	})
}

func (flow *branchSyncUpdateFlow) reviewFetch() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	plan := *flow.fetch
	prompt := fetchReviewPrompt(flow.target.c.Tr, plan)
	flow.target.c.Confirm(types.ConfirmOpts{Title: flow.target.c.Tr.BranchSyncFetchReviewTitle, Prompt: prompt, HandleConfirm: func() error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		return flow.executeFetch(plan)
	}, HandleClose: flow.backToMenu})
	return nil
}

func (flow *branchSyncUpdateFlow) executeFetch(plan git_commands.BranchFetchPlan) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.withOperationInputGuard(types.ItemOperationPulling, flow.fetchingMessage(), flow.quickUpdate, func(task gocui.Task) error {
		cmd, err := flow.target.git.Sync.BranchFetchCommand(plan, task)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		if err != nil {
			return err
		}
		if err := flow.retryFetch(task, plan, cmd.Run()); err != nil {
			return flow.fetchError(err)
		}
		update, err := flow.target.git.Sync.PrepareFetchedBranchUpdate(plan)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		err = helpers.BranchReservedRefusal(flow.target.c.HelperCommon, "fast-forward", err)
		if errors.Is(err, git_commands.ErrBranchSyncDiverged) {
			if flow.quickUpdate {
				tip, tipErr := flow.target.git.Sync.FetchedBranchTip(plan)
				if tipErr != nil {
					return tipErr
				}
				flow.target.c.OnUIThread(func() error { return flow.quickOffBranchDiverged(plan.Name(), plan.SourceOID(), tip) })
				return nil
			}
			flow.target.c.OnUIThread(func() error { return flow.showDiverged(plan.Name()) })
			return nil
		}
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			flow.update = &update
			if flow.quickUpdate {
				return flow.quickReviewOffBranch(update)
			}
			return flow.reviewUpdate()
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) reviewUpdate() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	plan := *flow.update
	tr := flow.target.c.Tr
	if !plan.NeedsUpdate() {
		if flow.collector == nil {
			flow.target.c.Toast(fmt.Sprintf(tr.BranchSyncAlreadyAheadToast, plan.Name(), flow.upstreamName()))
			return nil
		}
		return flow.target.c.Menu(types.CreateMenuOptions{
			Title:  fmt.Sprintf(tr.BranchSyncUpdateReviewTitle, plan.Name()),
			Prompt: flow.collectionContext() + fmt.Sprintf(tr.BranchSyncAlreadyAhead, plan.Name(), promptmark.RemoteBranch(flow.upstreamName())),
			Items: []*types.MenuItem{
				{CommandID: "branch.update-selected.noop-continue", Verb: "review-update", Label: flow.target.c.Tr.BranchSyncStackContinue, OpensMenu: true, OnPress: func() error { return flow.applyUpdate(plan) }},
				{CommandID: "branch.update-selected.noop-cancel", Verb: "cancel", Label: flow.target.c.Tr.Cancel, OnPress: flow.target.checkRepository},
			},
			HideCancel: true, OnCancel: flow.target.checkRepository,
		})
	}
	prompt := flow.collectionContext() + fastForwardPrompt(tr, plan)
	flow.target.c.Confirm(types.ConfirmOpts{Title: fmt.Sprintf(tr.BranchSyncUpdateReviewTitle, plan.Name()), Prompt: prompt, HandleConfirm: func() error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		return flow.applyUpdate(plan)
	}, HandleClose: flow.backToMenu})
	return nil
}

func (flow *branchSyncUpdateFlow) applyUpdate(plan git_commands.BranchFastForwardPlan) error {
	if flow.collector != nil {
		return flow.collectFastForward(plan)
	}
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.withOperation(types.ItemOperationPulling, fmt.Sprintf(flow.target.c.Tr.BranchSyncUpdateStatus, flow.info.Name), func(gocui.Task) error {
		err := flow.target.git.Sync.ApplyBranchFastForward(plan)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		return helpers.BranchReservedRefusal(flow.target.c.HelperCommon, "fast-forward", err)
	})
}

func (flow *branchSyncUpdateFlow) reinspectOffBranch() error {
	if flow.quickUpdate {
		return flow.changedError()
	}
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.collector != nil {
		return git_commands.ErrBranchSyncChanged
	}
	return flow.target.inspect(func(info git_commands.BranchSyncInfo) error {
		if info.HeadRef == info.FullRef {
			return fmt.Errorf(flow.target.c.Tr.BranchSyncOffBranchOnly, info.Name)
		}
		flow.info = info
		flow.fetch, flow.update = nil, nil
		return flow.menu()
	})
}

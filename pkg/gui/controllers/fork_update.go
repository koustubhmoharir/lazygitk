package controllers

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Update fetches first and asks for a reconciliation method against the
// captured target. Advanced pull remains available through its existing route.
func (self *SyncController) handleFocusedBranchUpdate() error {
	sources, problem := self.focusedBranchSyncSources()
	if disabled := self.branchSyncSourceDisabledReason(problem, branchSyncActionUpdate); disabled != nil {
		return fmt.Errorf("%s", disabled.Text)
	}
	if len(sources) != 1 {
		return self.chooseUpdateCommitTip(sources)
	}
	return self.startForkUpdate(sources[0])
}

func (self *SyncController) chooseUpdateCommitTip(sources []branchSyncSource) error {
	items := make([]*types.MenuItem, 0, len(sources))
	for _, source := range sources {
		items = append(items, &types.MenuItem{
			CommandID: "branch.update-choose", Verb: "update", Label: source.name,
			DisabledReason: self.branchSyncOperationDisabledReason(source.name),
			OnPress:        func() error { return self.startForkUpdate(branchSyncSource{name: source.name, selected: true}) },
		})
	}
	return self.c.Menu(types.CreateMenuOptions{Title: "Update branch", Prompt: self.c.Tr.BranchSyncCommitTipPrompt, Items: items})
}

func (self *SyncController) startForkUpdate(source branchSyncSource) error {
	target := newBranchSyncTarget(self.c, source)
	target.action = branchSyncActionUpdate
	return target.inspectWithInputGuard(true, func(info git_commands.BranchSyncInfo) error {
		flow := &branchSyncUpdateFlow{target: target, info: info, options: branchSyncUpdateDefaults(info), currentMode: info.HeadRef == info.FullRef, quickUpdate: true}
		return flow.quickStart()
	})
}

func (flow *branchSyncUpdateFlow) quickStart() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.info.UpstreamRemote == "" || flow.info.UpstreamRef == "" || flow.info.UpstreamTrackingRef == "" {
		return flow.quickConfigure("This branch has no usable tracking branch.")
	}
	if flow.options.Remote == "." {
		return flow.prepareLocalUpdate()
	}
	return flow.waitInspect(func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		remotes, err := flow.target.git.Sync.RemoteNames()
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error { return flow.quickChooseRemote(remotes) })
		return nil
	})
}

func (flow *branchSyncUpdateFlow) quickChooseRemote(remotes []string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if !slices.Contains(remotes, flow.options.Remote) {
		return flow.quickConfigure("The configured tracking remote is unavailable.")
	}
	if len(remotes) <= 1 {
		return flow.beginFetch()
	}
	items := make([]*types.MenuItem, 0, len(remotes))
	initial := 0
	for i, remote := range remotes {
		if remote == flow.options.Remote {
			initial = i
		}
		items = append(items, &types.MenuItem{CommandID: "branch.update.remote", Verb: "fetch", Label: remote, OnPress: func() error {
			if remote != flow.options.Remote {
				flow.quickUpdate = false
				flow.options.Remote = remote
				flow.options.TrackingRef = ""
				return flow.menu()
			}
			return flow.beginFetch()
		}})
	}
	return flow.target.c.Menu(types.CreateMenuOptions{Title: "Update", Prompt: "Choose a remote to fetch. The tracking remote is selected.", InitialIndex: initial, Items: items, OnCancel: flow.target.checkRepository})
}

func (flow *branchSyncUpdateFlow) quickComparison(current, target string, callback func(git_commands.ForkUpdateComparison) error) error {
	return flow.waitInspect(func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		comparison, err := flow.target.git.Sync.InspectForkUpdateComparison(current, target)
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			return callback(comparison)
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) quickPrompt(name, current, tracking string, c git_commands.ForkUpdateComparison) string {
	return helpers.TrackingPrompt(name, current, flow.options.TrackingRef, tracking, c)
}

func (flow *branchSyncUpdateFlow) quickChooseIntegration(review git_commands.CurrentPullReview, target string) error {
	return flow.quickComparison(review.SourceOID(), target, func(c git_commands.ForkUpdateComparison) error {
		prompt := flow.quickPrompt(review.Name(), review.SourceOID(), target, c)
		decision := forkUpdateDecision(c)
		if decision == forkUpdateNoop {
			flow.target.c.Toast(helpers.TrackingStatus(c))
			return nil
		}
		method := func(method git_commands.PullIntegrationMethod) func() error {
			return func() error { return flow.prepareIntegration(review, target, method) }
		}
		var items []*types.MenuItem
		if decision == forkUpdateBehind {
			items = append(items, &types.MenuItem{
				CommandID: "branch.update.ff", Verb: "integrate", Label: "Fast-forward", Keys: menuKey('f'),
				OnPress: method(git_commands.PullIntegrationFastForwardOnly),
			})

			items = append(items, &types.MenuItem{
				CommandID: "branch.update.merge-options", Verb: "integrate", Label: "Merge options", Keys: menuKey('m'), OpensMenu: true,
				OnPress: func() error { return flow.quickMethods(review, target, false) },
			})
		} else {
			items = append(items, &types.MenuItem{
				CommandID: "branch.update.rebase", Verb: "integrate", Label: "Rebase", Keys: menuKey('r'),
				OnPress: method(git_commands.PullIntegrationRebase),
			})
			items = append(items, &types.MenuItem{CommandID: "branch.update.merge", Verb: "integrate", Label: "Merge", Keys: menuKey('m'), OnPress: method(git_commands.PullIntegrationMerge)})

			items = append(items, &types.MenuItem{
				CommandID: "branch.update.other", Verb: "integrate", Label: "Other methods", Keys: menuKey('o'), OpensMenu: true,
				OnPress: func() error { return flow.quickMethods(review, target, true) },
			})
		}
		return flow.target.c.Menu(types.CreateMenuOptions{Title: "Update", Prompt: prompt, Items: items, OnCancel: flow.target.checkRepository})
	})
}

func (flow *branchSyncUpdateFlow) quickMethods(review git_commands.CurrentPullReview, target string, other bool) error {
	type option struct {
		label  string
		method git_commands.PullIntegrationMethod
	}
	methods := []option{{"Merge", git_commands.PullIntegrationMerge}, {"Merge with a merge commit", git_commands.PullIntegrationMergeNoFF}}
	if other {
		methods = []option{{"Merge with a merge commit", git_commands.PullIntegrationMergeNoFF}, {"Rebase preserving merges", git_commands.PullIntegrationRebaseMerges}, {"Interactive rebase", git_commands.PullIntegrationRebaseInteractive}, {"Configured default", git_commands.PullIntegrationDefault}}
	}
	items := make([]*types.MenuItem, 0, len(methods))
	for _, m := range methods {
		items = append(items, &types.MenuItem{CommandID: "branch.update." + pullIntegrationLeaf(m.method), Verb: "integrate", Label: m.label, OnPress: func() error { return flow.prepareIntegration(review, target, m.method) }})
	}
	return flow.target.c.Menu(types.CreateMenuOptions{Title: "Update", Items: items, OnCancel: func() error { return flow.quickChooseIntegration(review, target) }})
}

func (flow *branchSyncUpdateFlow) quickNotice(prompt string) error {
	return flow.target.c.Menu(types.CreateMenuOptions{Title: "Update", Prompt: prompt, Items: []*types.MenuItem{{CommandID: "branch.update.close", Verb: "cancel", Label: "Close", OnPress: flow.target.checkRepository}}, OnCancel: flow.target.checkRepository})
}

func (flow *branchSyncUpdateFlow) quickReviewOffBranch(plan git_commands.BranchFastForwardPlan) error {
	return flow.quickComparison(plan.OldOID(), plan.TargetOID(), func(c git_commands.ForkUpdateComparison) error {
		prompt := flow.quickPrompt(plan.Name(), plan.OldOID(), plan.TargetOID(), c)
		if !plan.NeedsUpdate() {
			flow.target.c.Toast(helpers.TrackingStatus(c))
			return nil
		}
		return flow.target.c.Menu(types.CreateMenuOptions{Title: "Update", Prompt: prompt, Items: []*types.MenuItem{{CommandID: "branch.update.ff", Verb: "integrate", Label: "Fast-forward", Keys: menuKey('f'), OnPress: func() error { return flow.applyUpdate(plan) }}}, OnCancel: flow.target.checkRepository})
	})
}

// waitInspect blocks stale queued input while the next decision is prepared.
func (flow *branchSyncUpdateFlow) waitInspect(run func(gocui.Task) error) error {
	return flow.target.wait(flow.quickUpdate, flow.target.c.Tr.BranchSyncInspecting, run)
}

func (flow *branchSyncUpdateFlow) quickOffBranchDiverged(name, current, tracking string) error {
	return flow.quickComparison(current, tracking, func(c git_commands.ForkUpdateComparison) error {
		return flow.quickNotice(flow.quickPrompt(name, current, tracking, c) + "\nCheck out this branch to merge or rebase it.")
	})
}

type forkUpdateDecisionKind uint8

const (
	forkUpdateNoop forkUpdateDecisionKind = iota
	forkUpdateBehind
	forkUpdateDiverged
)

func forkUpdateDecision(c git_commands.ForkUpdateComparison) forkUpdateDecisionKind {
	if c.Behind == 0 {
		return forkUpdateNoop
	}
	if c.Ahead == 0 {
		return forkUpdateBehind
	}
	return forkUpdateDiverged
}

func (flow *branchSyncUpdateFlow) quickConfigure(prompt string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	return flow.target.c.Menu(types.CreateMenuOptions{Title: "Update", Prompt: prompt, Items: []*types.MenuItem{
		{CommandID: "branch.update.setup", Verb: "configure", Label: "Set tracking branch", OnPress: func() error { return newBranchUpstreamFlow(flow.target.c, flow.info.Name).set() }},
		{CommandID: "branch.update.advanced", Verb: "pull", Label: "Advanced pull / configure target", OnPress: func() error { flow.quickUpdate = false; return flow.menu() }},
	}, OnCancel: flow.target.checkRepository})
}

// Only offer to change tracking when Git reports the configured source missing.
// Transport and authentication errors must reach the normal error handler.
func (flow *branchSyncUpdateFlow) fetchError(err error) error {
	if flow.quickUpdate && strings.Contains(err.Error(), "couldn't find remote ref "+flow.options.RemoteRef) {
		flow.target.c.OnUIThread(func() error { return flow.quickConfigure("The tracked branch no longer exists on the remote.") })
		return nil
	}
	return err
}

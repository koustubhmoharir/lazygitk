package controllers

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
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
	return self.c.Menu(types.CreateMenuOptions{Title: self.c.Tr.ForkUpdateChooseTitle, Prompt: self.c.Tr.BranchSyncCommitTipPrompt, Items: items})
}

func (self *SyncController) startForkUpdate(source branchSyncSource) error {
	target := newBranchSyncTarget(self.c, source)
	target.action = branchSyncActionUpdate
	return target.inspectWithInputGuard(true, func(info git_commands.BranchSyncInfo) error {
		flow := &branchSyncUpdateFlow{target: target, info: info, options: branchSyncUpdateDefaults(info), currentMode: info.HeadRef == info.FullRef, quickUpdate: true}
		return flow.quickStart()
	})
}

// quickStart says why the branch can't be updated when its tracking settings
// don't allow it, and otherwise goes on to the fetch.
func (flow *branchSyncUpdateFlow) quickStart() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	tr := flow.target.c.Tr
	info := flow.info
	return flow.waitInspect(fmt.Sprintf(tr.BranchSyncReadingTracking, info.Name), func(gocui.Task) error {
		if err := flow.target.checkRepository(); err != nil {
			return err
		}
		remotes, err := flow.target.git.Sync.RemoteNames()
		if err != nil {
			return err
		}
		localExists := false
		remote, merge := forkUpdateTracking(info)
		if remote == "." && merge != "" {
			localExists, err = flow.target.git.Sync.LocalUpstreamBranchExists(merge)
			if err != nil {
				return err
			}
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.target.checkRepository(); err != nil {
				return err
			}
			if problem := forkUpdateTrackingProblem(tr, info, remotes, localExists); problem != "" {
				return flow.quickConfigure(problem)
			}
			if remote == "." {
				return flow.prepareLocalUpdate()
			}
			return flow.quickChooseRemote(remotes)
		})
		return nil
	})
}

// forkUpdateTracking returns the remote and the branch that the branch tracks. Git's own answer comes
// first, because Git also resolves duplicated and inherited settings. It gives none for settings that it
// can't use; then the configured values tell what is wrong with them.
func forkUpdateTracking(info git_commands.BranchSyncInfo) (remote, merge string) {
	if info.UpstreamRemote != "" && info.UpstreamRef != "" {
		return info.UpstreamRemote, info.UpstreamRef
	}
	return info.ConfiguredRemote, info.ConfiguredMerge
}

// forkUpdateTrackingProblem says why the tracking settings of the branch do not
// allow an update, in the order that the checks are made. It returns "" when they
// do. remotes are the repository's remotes, and localExists tells whether the
// local branch that a "." remote tracks exists.
func forkUpdateTrackingProblem(tr *i18n.TranslationSet, info git_commands.BranchSyncInfo, remotes []string, localExists bool) string {
	remote, merge := forkUpdateTracking(info)
	switch {
	case info.HasTrackingConfig && remote == "" && merge == "":
		// The settings are duplicated or inherited, so their values are not known.
		return fmt.Sprintf(tr.ForkUpdateTrackingUnclear, info.Name)
	case remote == "" || merge == "":
		// Git has no upstream for the branch, although some of the settings are there.
		return fmt.Sprintf(tr.ForkUpdateNoTracking, info.Name)
	case looksLikeBranchSyncRemoteURL(remote):
		return fmt.Sprintf(tr.ForkUpdateTrackingURL, info.Name, trackedBranch(merge))
	case remote == ".":
		if !localExists {
			return fmt.Sprintf(tr.ForkUpdateNoLocalBranch, info.Name, trackedBranch(merge))
		}
		return ""
	case !slices.Contains(remotes, remote):
		return fmt.Sprintf(tr.ForkUpdateNoRemote, info.Name, trackedBranch(merge), remote)
	case info.UpstreamTrackingRef == "":
		return fmt.Sprintf(tr.ForkUpdateNoRefspec, info.Name, trackedBranch(merge), remote, remote)
	}
	return ""
}

// quickChooseRemote asks which remote to fetch from when there is a choice. The
// tracked remote is selected.
func (flow *branchSyncUpdateFlow) quickChooseRemote(remotes []string) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	tr := flow.target.c.Tr
	name := flow.info.Name
	if len(remotes) <= 1 {
		return flow.beginFetch()
	}
	items := make([]*types.MenuItem, 0, len(remotes))
	initial := 0
	for i := range remotes {
		chosen := remotes[i]
		label := chosen
		if chosen == flow.options.Remote {
			initial = i
			label = fmt.Sprintf(tr.ForkUpdateTrackedRemote, chosen, name)
		}
		items = append(items, &types.MenuItem{CommandID: "branch.update.remote", Verb: "fetch", Label: label, OnPress: func() error {
			if chosen != flow.options.Remote {
				flow.quickUpdate = false
				flow.options.Remote = chosen
				flow.options.TrackingRef = ""
				return flow.menu()
			}
			return flow.beginFetch()
		}})
	}
	return flow.target.c.Menu(types.CreateMenuOptions{Title: tr.ForkUpdateTitle, Prompt: tr.ForkUpdateChooseRemote, InitialIndex: initial, Items: items, OnCancel: flow.target.checkRepository})
}

// quickComparison reads how the branch and the commit it tracks differ, then
// calls callback on the UI thread.
func (flow *branchSyncUpdateFlow) quickComparison(current, target string, callback func(git_commands.ForkUpdateComparison) error) error {
	message := fmt.Sprintf(flow.target.c.Tr.ForkUpdateComparing, flow.info.Name, flow.trackedName())
	return flow.waitInspect(message, func(gocui.Task) error {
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
	return helpers.TrackingPrompt(flow.target.c.Tr, name, current, flow.options.TrackingRef, tracking, c)
}

func (flow *branchSyncUpdateFlow) quickChooseIntegration(review git_commands.CurrentPullReview, target string) error {
	tr := flow.target.c.Tr
	return flow.quickComparison(review.SourceOID(), target, func(c git_commands.ForkUpdateComparison) error {
		prompt := flow.quickPrompt(review.Name(), review.SourceOID(), target, c)
		decision := forkUpdateDecision(c)
		if decision == forkUpdateNoop {
			flow.target.c.Toast(helpers.TrackingStatus(tr, c))
			return nil
		}
		method := func(method git_commands.PullIntegrationMethod) func() error {
			return func() error { return flow.prepareIntegration(review, target, method) }
		}
		var items []*types.MenuItem
		if decision == forkUpdateBehind {
			items = append(items, &types.MenuItem{
				CommandID: "branch.update.ff", Verb: "integrate", Label: tr.ForkUpdateFastForward, Keys: menuKey('f'),
				OnPress: method(git_commands.PullIntegrationFastForwardOnly),
			})

			items = append(items, &types.MenuItem{
				CommandID: "branch.update.merge-options", Verb: "integrate", Label: tr.ForkUpdateMergeOptions, Keys: menuKey('m'), OpensMenu: true,
				OnPress: func() error { return flow.quickMethods(review, target, false) },
			})
		} else {
			items = append(items, &types.MenuItem{
				CommandID: "branch.update.rebase", Verb: "integrate", Label: tr.ForkUpdateRebase, Keys: menuKey('r'),
				OnPress: method(git_commands.PullIntegrationRebase),
			})
			items = append(items, &types.MenuItem{CommandID: "branch.update.merge", Verb: "integrate", Label: tr.ForkUpdateMerge, Keys: menuKey('m'), OnPress: method(git_commands.PullIntegrationMerge)})

			items = append(items, &types.MenuItem{
				CommandID: "branch.update.other", Verb: "integrate", Label: tr.ForkUpdateMoreOptions, Keys: menuKey('o'), OpensMenu: true,
				OnPress: func() error { return flow.quickMethods(review, target, true) },
			})
		}
		return flow.target.c.Menu(types.CreateMenuOptions{Title: tr.ForkUpdateTitle, Prompt: prompt, Items: items, OnCancel: flow.target.checkRepository})
	})
}

func (flow *branchSyncUpdateFlow) quickMethods(review git_commands.CurrentPullReview, target string, other bool) error {
	tr := flow.target.c.Tr
	type option struct {
		label  string
		method git_commands.PullIntegrationMethod
	}
	methods := []option{{tr.ForkUpdateMerge, git_commands.PullIntegrationMerge}, {tr.ForkUpdateMergeAlways, git_commands.PullIntegrationMergeNoFF}}
	if other {
		methods = []option{{tr.ForkUpdateMergeAlways, git_commands.PullIntegrationMergeNoFF}, {tr.ForkUpdateRebaseMerges, git_commands.PullIntegrationRebaseMerges}, {tr.ForkUpdateInteractiveRebase, git_commands.PullIntegrationRebaseInteractive}, {tr.ForkUpdateConfiguredDefault, git_commands.PullIntegrationDefault}}
	}
	items := make([]*types.MenuItem, 0, len(methods))
	for _, m := range methods {
		items = append(items, &types.MenuItem{CommandID: "branch.update." + pullIntegrationLeaf(m.method), Verb: "integrate", Label: m.label, OnPress: func() error { return flow.prepareIntegration(review, target, m.method) }})
	}
	return flow.target.c.Menu(types.CreateMenuOptions{Title: tr.ForkUpdateTitle, Items: items, OnCancel: func() error { return flow.quickChooseIntegration(review, target) }})
}

func (flow *branchSyncUpdateFlow) quickNotice(prompt string) error {
	return flow.target.c.Menu(types.CreateMenuOptions{Title: flow.target.c.Tr.ForkUpdateTitle, Prompt: prompt, Items: []*types.MenuItem{{CommandID: "branch.update.close", Verb: "cancel", Label: flow.target.c.Tr.Close, OnPress: flow.target.checkRepository}}, OnCancel: flow.target.checkRepository})
}

func (flow *branchSyncUpdateFlow) quickReviewOffBranch(plan git_commands.BranchFastForwardPlan) error {
	tr := flow.target.c.Tr
	return flow.quickComparison(plan.OldOID(), plan.TargetOID(), func(c git_commands.ForkUpdateComparison) error {
		prompt := flow.quickPrompt(plan.Name(), plan.OldOID(), plan.TargetOID(), c)
		if !plan.NeedsUpdate() {
			flow.target.c.Toast(helpers.TrackingStatus(tr, c))
			return nil
		}
		return flow.target.c.Menu(types.CreateMenuOptions{Title: tr.ForkUpdateTitle, Prompt: prompt, Items: []*types.MenuItem{{CommandID: "branch.update.ff", Verb: "integrate", Label: tr.ForkUpdateFastForward, Keys: menuKey('f'), OnPress: func() error { return flow.applyUpdate(plan) }}}, OnCancel: flow.target.checkRepository})
	})
}

// waitInspect blocks stale queued input while the next decision is prepared.
// The message says what is being read or done.
func (flow *branchSyncUpdateFlow) waitInspect(message string, run func(gocui.Task) error) error {
	return flow.target.wait(flow.quickUpdate, message, run)
}

func (flow *branchSyncUpdateFlow) quickOffBranchDiverged(name, current, tracking string) error {
	return flow.quickComparison(current, tracking, func(c git_commands.ForkUpdateComparison) error {
		return flow.quickNotice(flow.quickPrompt(name, current, tracking, c) + "\n" + fmt.Sprintf(flow.target.c.Tr.ForkUpdateCheckoutToIntegrate, name))
	})
}

// trackedName is the tracked branch as the user sees it: remote/branch, or just
// the local branch when the remote is ".".
func (flow *branchSyncUpdateFlow) trackedName() string {
	if flow.options.Remote == "." {
		return trackedBranch(flow.options.RemoteRef)
	}
	return strings.TrimPrefix(flow.options.TrackingRef, "refs/remotes/")
}

// trackedMarkedName is trackedName marked as the name of the tracking ref it
// comes from, so that it is shown as a remote or a local branch.
func (flow *branchSyncUpdateFlow) trackedMarkedName() string {
	ref := flow.options.TrackingRef
	if flow.options.Remote == "." {
		ref = flow.options.RemoteRef
	}
	return promptmark.RefAs(ref, flow.trackedName())
}

// preparingFetchMessage and fetchingMessage name the branch and the remote that
// a fetch of the tracked branch uses.
func (flow *branchSyncUpdateFlow) preparingFetchMessage() string {
	return fmt.Sprintf(flow.target.c.Tr.ForkUpdatePreparingFetch, trackedBranch(flow.options.RemoteRef), flow.options.Remote)
}

func (flow *branchSyncUpdateFlow) fetchingMessage() string {
	return fmt.Sprintf(flow.target.c.Tr.BranchSyncFetchStatus, trackedBranch(flow.options.RemoteRef), flow.options.Remote)
}

// trackedBranch is the name of a branch from its full ref, such as refs/heads/main.
func trackedBranch(ref string) string {
	return strings.TrimPrefix(ref, "refs/heads/")
}

// forkUpdateChangedError says that the branch changed while the update was
// being reviewed. It unwraps to git_commands.ErrBranchSyncChanged, which
// callers still test with errors.Is.
type forkUpdateChangedError struct{ message string }

func (err forkUpdateChangedError) Error() string { return err.message }

func (err forkUpdateChangedError) Unwrap() error { return git_commands.ErrBranchSyncChanged }

func (flow *branchSyncUpdateFlow) changedError() error {
	return forkUpdateChangedError{message: fmt.Sprintf(flow.target.c.Tr.ForkUpdateChanged, flow.info.Name)}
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
	tr := flow.target.c.Tr
	return flow.target.c.Menu(types.CreateMenuOptions{Title: tr.ForkUpdateTitle, Prompt: prompt, Items: []*types.MenuItem{
		{CommandID: "branch.update.setup", Verb: "configure", Label: tr.ForkUpdateSetTracking, OnPress: func() error { return newBranchUpstreamFlow(flow.target.c, flow.info.Name).set() }},
		{CommandID: "branch.update.advanced", Verb: "pull", Label: tr.ForkUpdatePullOptions, OnPress: func() error { flow.quickUpdate = false; return flow.menu() }},
	}, OnCancel: flow.target.checkRepository})
}

// Only offer to change tracking when Git reports the configured source missing.
// Transport and authentication errors must reach the normal error handler.
func (flow *branchSyncUpdateFlow) fetchError(err error) error {
	if flow.quickUpdate && strings.Contains(err.Error(), "couldn't find remote ref "+flow.options.RemoteRef) {
		flow.target.c.OnUIThread(func() error {
			return flow.quickConfigure(fmt.Sprintf(flow.target.c.Tr.ForkUpdateBranchGone, flow.info.Name, trackedBranch(flow.options.RemoteRef), flow.options.Remote))
		})
		return nil
	}
	return err
}

package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// pullBranchSource routes current-branch pulls through a captured review.
// Selected off-branch sources continue to use the established ref-only flow.
func (self *SyncController) pullBranchSource(source branchSyncSource) error {
	target := newBranchSyncTarget(self.c, source)
	target.action = branchSyncActionUpdate
	return target.inspect(func(info git_commands.BranchSyncInfo) error {
		current := info.HeadRef == info.FullRef
		flow := &branchSyncUpdateFlow{target: target, info: info, options: branchSyncUpdateDefaults(info), currentMode: current}
		flow.stackChoice = func() error { return self.reviewBranchStackUpdate(target, flow.info) }
		return flow.menu()
	})
}

func (flow *branchSyncUpdateFlow) currentModeValid() error {
	return flow.target.checkRepository()
}

func (flow *branchSyncUpdateFlow) prepareLocalUpdate() error {
	if flow.currentMode {
		return flow.prepareCurrentLocalUpdate()
	}
	return flow.prepareOffBranchLocalUpdate()
}

func (flow *branchSyncUpdateFlow) prepareFetch() error {
	if flow.currentMode {
		return flow.prepareCurrentFetch()
	}
	return flow.prepareOffBranchFetch()
}

func (flow *branchSyncUpdateFlow) reinspect() error {
	if flow.currentMode {
		return flow.reinspectCurrent()
	}
	return flow.reinspectOffBranch()
}

func (flow *branchSyncUpdateFlow) prepareCurrentLocalUpdate() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	name, sourceOID, upstreamRef := flow.info.Name, flow.info.OID, flow.options.RemoteRef
	return flow.waitInspect(fmt.Sprintf(flow.target.c.Tr.ForkUpdateComparing, name, flow.trackedName()), func(gocui.Task) error {
		if err := flow.currentModeValid(); err != nil {
			return err
		}
		review, targetOID, err := flow.target.git.Sync.PrepareLocalCurrentPullReview(name, sourceOID, upstreamRef)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.currentModeValid(); err != nil {
				return err
			}
			if flow.quickUpdate {
				return flow.quickChooseIntegration(review, targetOID)
			}
			return flow.chooseIntegration(review, targetOID)
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) chooseIntegration(review git_commands.CurrentPullReview, targetOID string) error {
	if err := flow.currentModeValid(); err != nil {
		return err
	}
	return flow.waitInspect(fmt.Sprintf(flow.target.c.Tr.BranchSyncCheckingBranch, review.Name()), func(gocui.Task) error {
		localSubject, err := flow.target.git.Sync.CommitSubject(review.SourceOID())
		if err != nil {
			return err
		}
		targetSubject, err := flow.target.git.Sync.CommitSubject(targetOID)
		if err != nil {
			return err
		}
		defaultPlan, defaultErr := flow.target.git.Sync.PrepareCurrentPullIntegration(review, targetOID, git_commands.PullIntegrationDefault)
		if errors.Is(defaultErr, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspectCurrent() })
			return nil
		}
		if defaultErr != nil && !isUnavailableCurrentPullDefault(defaultErr) {
			return defaultErr
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.currentModeValid(); err != nil {
				return err
			}
			return flow.presentIntegrationChoices(review, targetOID, defaultPlan, defaultErr, localSubject, targetSubject)
		})
		return nil
	})
}

func isUnavailableCurrentPullDefault(err error) bool {
	return errors.Is(err, git_commands.ErrPullIntegrationChoiceRequired) ||
		errors.Is(err, git_commands.ErrRebaseRequiresClean) ||
		errors.Is(err, git_commands.ErrBranchSyncDiverged) ||
		errors.Is(err, git_commands.ErrPullConfiguredDefaultUnusable)
}

// presentIntegrationChoices is the menu of methods. The subjects are those of the
// branch's commit and of the tracked commit.
func (flow *branchSyncUpdateFlow) presentIntegrationChoices(review git_commands.CurrentPullReview, targetOID string, defaultPlan git_commands.CurrentPullIntegrationPlan, defaultErr error, localSubject, targetSubject string) error {
	if err := flow.currentModeValid(); err != nil {
		return err
	}
	methods := []struct {
		method git_commands.PullIntegrationMethod
		label  string
	}{
		{git_commands.PullIntegrationDefault, flow.target.c.Tr.BranchSyncIntegrationDefault},
		{git_commands.PullIntegrationFastForwardOnly, flow.target.c.Tr.BranchSyncIntegrationFFOnly},
		{git_commands.PullIntegrationMerge, flow.target.c.Tr.BranchSyncIntegrationMerge},
		{git_commands.PullIntegrationMergeNoFF, flow.target.c.Tr.BranchSyncIntegrationNoFF},
		{git_commands.PullIntegrationRebase, flow.target.c.Tr.BranchSyncIntegrationRebase},
		{git_commands.PullIntegrationRebaseMerges, flow.target.c.Tr.BranchSyncIntegrationMerges},
		{git_commands.PullIntegrationRebaseInteractive, flow.target.c.Tr.BranchSyncIntegrationInteractive},
	}
	items := make([]*types.MenuItem, 0, len(methods))
	for _, choice := range methods {
		item := &types.MenuItem{CommandID: "branch.pull-current." + pullIntegrationLeaf(choice.method), Verb: "integrate", Label: choice.label, OnPress: func() error { return flow.prepareIntegration(review, targetOID, choice.method) }}
		if choice.method == git_commands.PullIntegrationDefault {
			if defaultErr != nil {
				item.DisabledReason = &types.DisabledReason{Text: defaultErr.Error()}
				item.Tooltip = defaultErr.Error()
			}
			if defaultErr == nil {
				if defaultPlan.UsesConfiguredRebaseOptions() {
					item.Label = flow.target.c.Tr.BranchSyncIntegrationConfiguredRebase
				}
				if defaultPlan.Method() == git_commands.PullIntegrationConfiguredMerge {
					item.Label = flow.target.c.Tr.BranchSyncIntegrationConfiguredMerge
				}
			}
		}
		items = append(items, item)
	}
	prompt := flow.collectionContext() + fmt.Sprintf(flow.target.c.Tr.BranchSyncIntegrationSummary,
		commitLabel(review.SourceOID(), localSubject), promptmark.RemoteBranch(flow.upstreamName()), commitLabel(targetOID, targetSubject))
	return flow.target.c.Menu(types.CreateMenuOptions{Title: fmt.Sprintf(flow.target.c.Tr.BranchSyncIntegrationMenu, review.Name()), Prompt: prompt, Items: items, OnCancel: flow.target.checkRepository})
}

func pullIntegrationLeaf(method git_commands.PullIntegrationMethod) string {
	switch method {
	case git_commands.PullIntegrationDefault:
		return "default"
	case git_commands.PullIntegrationFastForwardOnly:
		return "ff-only"
	case git_commands.PullIntegrationMerge:
		return "merge"
	case git_commands.PullIntegrationMergeNoFF:
		return "merge-no-ff"
	case git_commands.PullIntegrationRebase:
		return "rebase"
	case git_commands.PullIntegrationRebaseMerges:
		return "rebase-merges"
	case git_commands.PullIntegrationRebaseInteractive:
		return "rebase-interactive"
	default:
		panic("unknown current pull integration method")
	}
}

func (flow *branchSyncUpdateFlow) prepareIntegration(review git_commands.CurrentPullReview, targetOID string, requested git_commands.PullIntegrationMethod) error {
	if err := flow.currentModeValid(); err != nil {
		return err
	}
	return flow.waitInspect(fmt.Sprintf(flow.target.c.Tr.ForkUpdateCheckingOverwrites, review.Name()), func(gocui.Task) error {
		plan, err := flow.target.git.Sync.PrepareCurrentPullIntegration(review, targetOID, requested)
		if err != nil {
			if errors.Is(err, git_commands.ErrBranchSyncChanged) {
				flow.target.c.OnUIThread(func() error { return flow.reinspectCurrent() })
				return nil
			}
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.currentModeValid(); err != nil {
				return err
			}
			if flow.quickUpdate && requested != git_commands.PullIntegrationDefault && plan.ReplayBaseOID() == plan.TargetOID() {
				return flow.reviewIgnoredIntegration(plan)
			}
			return flow.reviewIntegration(plan)
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) reviewIntegration(plan git_commands.CurrentPullIntegrationPlan) error {
	if err := flow.currentModeValid(); err != nil {
		return err
	}
	prompt := flow.integrationReviewPrompt(plan, false)
	flow.target.c.Confirm(types.ConfirmOpts{Title: flow.target.c.Tr.BranchSyncIntegrationReviewTitle, Prompt: prompt, HandleConfirm: func() error {
		if err := flow.currentModeValid(); err != nil {
			return err
		}
		return flow.reviewIgnoredIntegration(plan)
	}, HandleClose: flow.target.checkRepository})
	return nil
}

// integrationReviewPrompt says what the integration will do, in paragraphs. The
// question comes first, then the settings that Git applies on its own.
//
// With statement, the paragraph says what will happen, instead of asking.
func (flow *branchSyncUpdateFlow) integrationReviewPrompt(plan git_commands.CurrentPullIntegrationPlan, statement bool) string {
	tr := flow.target.c.Tr
	paragraphs := []string{fmt.Sprintf(flow.integrationWording(plan, statement), plan.Name(), flow.trackedMarkedName(), utils.ShortHash(plan.TargetOID()))}
	if plan.UsesConfiguredRebaseOptions() {
		paragraphs = append(paragraphs, tr.BranchSyncIntegrationRebaseOptions)
	}
	if plan.Method() == git_commands.PullIntegrationConfiguredMerge {
		var lines []string
		if plan.MergeOptions() != "" {
			lines = append(lines, fmt.Sprintf(tr.BranchSyncIntegrationMergeOptionLine, plan.Name(), plan.MergeOptions()))
		}
		if plan.ConfiguredMergeFF() != "" {
			lines = append(lines, fmt.Sprintf(tr.BranchSyncIntegrationFFOptionLine, plan.ConfiguredMergeFF()))
		}
		if len(lines) > 0 {
			paragraphs = append(paragraphs, strings.Join(lines, "\n"))
		}
	}
	if plan.ReplayBaseOID() != "" && plan.ReplayBaseOID() != plan.TargetOID() {
		paragraphs = append(paragraphs, fmt.Sprintf(tr.BranchSyncIntegrationReplayBase, plan.Name(), utils.ShortHash(plan.ReplayBaseOID())))
	}
	return flow.collectionContext() + strings.Join(paragraphs, "\n\n")
}

// integrationWording is the question that the integration prompt asks, or with
// statement the statement of what it will do, for the method that the plan
// resolved to.
func (flow *branchSyncUpdateFlow) integrationWording(plan git_commands.CurrentPullIntegrationPlan, statement bool) string {
	tr := flow.target.c.Tr
	type wording struct{ question, statement string }
	var words wording
	switch {
	case plan.UsesConfiguredRebaseOptions():
		words = wording{tr.BranchSyncIntegrationAskConfiguredRebase, tr.BranchSyncIntegrationStatementConfiguredRebase}
	case plan.Method() == git_commands.PullIntegrationConfiguredMerge:
		words = wording{tr.BranchSyncIntegrationAskConfiguredMerge, tr.BranchSyncIntegrationStatementConfiguredMerge}
	default:
		switch plan.Method() {
		case git_commands.PullIntegrationFastForwardOnly:
			words = wording{tr.BranchSyncIntegrationAskFastForward, tr.BranchSyncIntegrationStatementFastForward}
		case git_commands.PullIntegrationMergeNoFF:
			words = wording{tr.BranchSyncIntegrationAskNoFF, tr.BranchSyncIntegrationStatementNoFF}
		case git_commands.PullIntegrationRebase:
			words = wording{tr.BranchSyncIntegrationAskRebase, tr.BranchSyncIntegrationStatementRebase}
		case git_commands.PullIntegrationRebaseMerges:
			words = wording{tr.BranchSyncIntegrationAskRebaseMerges, tr.BranchSyncIntegrationStatementRebaseMerges}
		case git_commands.PullIntegrationRebaseInteractive:
			words = wording{tr.BranchSyncIntegrationAskInteractive, tr.BranchSyncIntegrationStatementInteractive}
		default:
			words = wording{tr.BranchSyncIntegrationAskMerge, tr.BranchSyncIntegrationStatementMerge}
		}
	}
	if statement {
		return words.statement
	}
	return words.question
}

// integrationProgress says what the integration does while it runs.
func (flow *branchSyncUpdateFlow) integrationProgress(plan git_commands.CurrentPullIntegrationPlan) string {
	tr := flow.target.c.Tr
	switch plan.Method() {
	case git_commands.PullIntegrationFastForwardOnly:
		return fmt.Sprintf(tr.BranchSyncUpdateStatus, plan.Name())
	case git_commands.PullIntegrationRebase, git_commands.PullIntegrationRebaseMerges, git_commands.PullIntegrationRebaseInteractive:
		return fmt.Sprintf(tr.ForkUpdateRebasingOnto, plan.Name(), flow.trackedName())
	default:
		return fmt.Sprintf(tr.ForkUpdateMergingTracked, flow.trackedName(), plan.Name())
	}
}

func (flow *branchSyncUpdateFlow) reviewIgnoredIntegration(plan git_commands.CurrentPullIntegrationPlan) error {
	if err := flow.currentModeValid(); err != nil {
		return err
	}
	if len(plan.IgnoredFiles()) == 0 {
		return flow.executeIntegration(plan)
	}
	return flow.target.reviewIgnoredApproval(plan, flow.integrationReviewPrompt(plan, false), flow.executeIntegration, flow.target.checkRepository)
}

// reviewIgnoredApproval is the Cancel / approve menu for ignored files that Git
// may overwrite. Pull and batch fast-forward share it: approve receives the plan marked as
// approved, and cancel (also the menu's Escape) decides what the caller does
// next. Inspection entries reopen this same menu.
func (target *branchSyncTarget) reviewIgnoredApproval(plan git_commands.CurrentPullIntegrationPlan, reviewPrompt string, approve func(git_commands.CurrentPullIntegrationPlan) error, cancel func() error) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	// The approval leads so the reviewed action is selected; Cancel follows it.
	items := []*types.MenuItem{{CommandID: "branch.pull-current.approve-ignored-risk", Verb: "integrate", Label: target.c.Tr.BranchSyncIntegrationApproveIgnored, OnPress: func() error { return approve(plan.WithIgnoredFilesApproved()) }}, {CommandID: "branch.pull-current.cancel-ignored-risk", Verb: "cancel", Label: target.c.Tr.Cancel, OnPress: cancel}}
	for _, path := range plan.IgnoredFiles() {
		quoted := fmt.Sprintf("%q", path)
		items = append(items, &types.MenuItem{CommandID: "branch.pull-current.inspect-ignored-path", Verb: "inspect", Label: quoted, Tooltip: quoted, OpensMenu: true, OnPress: func() error {
			return target.reviewIgnoredApproval(plan, reviewPrompt, approve, cancel)
		}})
	}
	return target.c.Menu(types.CreateMenuOptions{Title: target.c.Tr.BranchSyncIntegrationIgnoredTitle, Prompt: reviewPrompt + target.c.Tr.BranchSyncIntegrationIgnoredPrompt, HideCancel: true, Items: items, OnCancel: cancel})
}

func (flow *branchSyncUpdateFlow) executeIntegration(plan git_commands.CurrentPullIntegrationPlan) error {
	if err := flow.currentModeValid(); err != nil {
		return err
	}
	if flow.collector != nil {
		return flow.collectIntegration(plan)
	}
	return flow.target.runReviewedIntegration(plan, flow.integrationProgress(plan), func(err error) error {
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			return flow.reprepareAfterChange(plan)
		}
		if errors.Is(err, git_commands.ErrPullIgnoredApprovalRequired) {
			return flow.reprepareRisk(plan)
		}
		return err
	}, flow.target.integrationSubprocessResult)
}

func (flow *branchSyncUpdateFlow) reprepareAfterChange(plan git_commands.CurrentPullIntegrationPlan) error {
	review := plan.Review()
	return flow.waitInspect(fmt.Sprintf(flow.target.c.Tr.ForkUpdateCheckingOverwrites, plan.Name()), func(gocui.Task) error {
		fresh, err := flow.target.git.Sync.PrepareCurrentPullIntegration(review, plan.TargetOID(), plan.RequestedMethod())
		flow.target.c.OnUIThread(func() error {
			if errors.Is(err, git_commands.ErrBranchSyncChanged) {
				return flow.reinspectCurrent()
			}
			if err != nil {
				return err
			}
			return flow.reviewIntegration(fresh)
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) reprepareRisk(plan git_commands.CurrentPullIntegrationPlan) error {
	return flow.prepareIntegration(plan.Review(), plan.TargetOID(), plan.RequestedMethod())
}

func (flow *branchSyncUpdateFlow) prepareCurrentFetch() error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	if flow.options.Remote == "." {
		return flow.prepareLocalUpdate()
	}
	name, sourceOID, options := flow.info.Name, flow.info.OID, flow.options
	return flow.waitInspect(flow.preparingFetchMessage(), func(task gocui.Task) error {
		if err := flow.currentModeValid(); err != nil {
			return err
		}
		review, err := flow.target.git.Sync.PrepareCurrentPullReview(name, sourceOID, options.TrackingRef)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		if err != nil {
			return err
		}
		fetch, err := flow.target.git.Sync.PrepareCurrentBranchFetch(name, sourceOID, options)
		if errors.Is(err, git_commands.ErrBranchSyncChanged) {
			flow.target.c.OnUIThread(func() error { return flow.reinspect() })
			return nil
		}
		if err != nil {
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.currentModeValid(); err != nil {
				return err
			}
			if flow.quickUpdate {
				return flow.executeCurrentFetch(review, fetch)
			}
			return flow.confirmCurrentFetch(review, fetch)
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) confirmCurrentFetch(review git_commands.CurrentPullReview, plan git_commands.BranchFetchPlan) error {
	if err := flow.target.checkRepository(); err != nil {
		return err
	}
	prompt := fetchReviewPrompt(flow.target.c.Tr, plan)
	flow.target.c.Confirm(types.ConfirmOpts{Title: flow.target.c.Tr.BranchSyncFetchReviewTitle, Prompt: prompt, HandleConfirm: func() error {
		if err := flow.currentModeValid(); err != nil {
			return err
		}
		return flow.executeCurrentFetch(review, plan)
	}, HandleClose: flow.backToMenu})
	return nil
}

func (flow *branchSyncUpdateFlow) executeCurrentFetch(review git_commands.CurrentPullReview, plan git_commands.BranchFetchPlan) error {
	if err := flow.currentModeValid(); err != nil {
		return err
	}
	return flow.target.withOperationInputGuard(types.ItemOperationPulling, flow.fetchingMessage(), flow.quickUpdate, func(task gocui.Task) error {
		cmd, err := flow.target.git.Sync.BranchFetchCommand(plan, task)
		if err != nil {
			if errors.Is(err, git_commands.ErrBranchSyncChanged) {
				flow.target.c.OnUIThread(func() error { return flow.reinspect() })
				return nil
			}
			return err
		}
		if err := flow.retryFetch(task, plan, cmd.Run()); err != nil {
			return flow.fetchError(err)
		}
		tip, err := flow.target.git.Sync.FetchedBranchTip(plan)
		if err != nil {
			if errors.Is(err, git_commands.ErrBranchSyncChanged) {
				flow.target.c.OnUIThread(func() error { return flow.reinspect() })
				return nil
			}
			return err
		}
		flow.target.c.OnUIThread(func() error {
			if err := flow.currentModeValid(); err != nil {
				return err
			}
			if flow.quickUpdate {
				return flow.quickChooseIntegration(review, tip)
			}
			return flow.chooseIntegration(review, tip)
		})
		return nil
	})
}

func (flow *branchSyncUpdateFlow) reinspectCurrent() error {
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
		if info.HeadRef != info.FullRef {
			return flow.target.noLongerCurrentError()
		}
		flow.info = info
		flow.fetch, flow.update = nil, nil
		return flow.menu()
	})
}

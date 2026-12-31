package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

func (self *BasicCommitsController) branchPlacementBinding(opts types.KeybindingsOpts) *types.Binding {
	return &types.Binding{
		CommandID: "branch.place-at-selected-commit", Verb: "place-branch",
		Keys:    opts.GetKeys(opts.Config.Commits.CreateMoveBranch),
		Handler: self.beginBranchPlacement,
		GetDisabledReason: func() *types.DisabledReason {
			_, reason := self.branchPlacementSource()
			return reason
		},
		Description: self.c.Tr.CreateMoveBranchHere,
		Tooltip:     self.c.Tr.PlaceBranchTooltip,
		OpensMenu:   true,
	}
}

func (self *BasicCommitsController) branchPlacementSource() (string, *types.DisabledReason) {
	selected, start, end := self.context.GetSelectedItems()
	// Fork: several selected commits name no single target, which says so.
	if set, ok := self.context.(context.CommitSetHolder); ok && set.MultiSelectActive() || len(selected) > 1 || start != end {
		return "", &types.DisabledReason{Text: self.c.Tr.PlaceBranchSeveralCommits}
	}
	if len(selected) != 1 || selected[0] == nil || !isFullSelectedCommitOID(selected[0].Hash()) {
		return "", &types.DisabledReason{Text: self.c.Tr.PlaceBranchSelectCommit}
	}
	return selected[0].Hash(), nil
}

func (self *BasicCommitsController) beginBranchPlacement() error {
	oid, reason := self.branchPlacementSource()
	if reason != nil {
		return disabledReasonError(reason)
	}
	flow := &branchPlacementFlow{c: self.c, git: self.c.Git(), oid: oid}
	return flow.promptName()
}

func (flow *branchPlacementFlow) promptName() error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	flow.c.Prompt(types.PromptOpts{
		Title:               fmt.Sprintf(flow.c.Tr.PlaceBranchNamePrompt, utils.ShortHash(flow.oid)),
		FindSuggestionsFunc: flow.c.Helpers().Suggestions.GetBranchNameSuggestionsFunc(),
		InitialContent:      flow.initialName,
		PreserveWhitespace:  true,
		AllowEditSuggestion: true,
		HandleClose:         flow.checkRepository,
		HandleConfirm:       func(name string) error { return flow.prepare(name, false) },
	})
	return nil
}

// A flow captures repository identity and source before any prompt/worker.
// No callback reads a later selected commit or silently redirects to a new repo.
type branchPlacementFlow struct {
	c                  *ControllerCommon
	git                *commands.GitCommand
	oid                string
	initialName        string
	validateRepository func() error
	// Fork: afterApply, when set, runs on the UI thread once a branch has been written and
	// the post-apply refresh has landed (see apply). It is not run when the write fails, or
	// when nothing is written. Fork's show-in-commits flow uses it to show the commit again
	// (see createBranchAndShowCommit). Ordinary n b leaves it nil.
	afterApply func() error
}

func (flow *branchPlacementFlow) checkRepository() error {
	if flow.validateRepository != nil {
		return flow.validateRepository()
	}
	if flow.c.Git() != flow.git {
		return errors.New(flow.c.Tr.PlaceBranchRepositoryChanged)
	}
	return nil
}

func (flow *branchPlacementFlow) prepare(name string, changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	return flow.c.WithWaitingStatus(fmt.Sprintf(flow.c.Tr.PlaceBranchWorkingStatus, name), func(gocui.Task) error {
		plan, err := flow.git.Branch.PrepareBranchPlacement(name, flow.oid)
		if err != nil {
			return helpers.BranchPlacementRefusal(flow.c.HelperCommon, err)
		}
		review, err := flow.review(plan)
		if err != nil {
			return err
		}
		flow.c.OnUIThread(func() error { return flow.present(review, changed) })
		return nil
	})
}

// branchPlacementReview is a plan with the commit labels its question shows.
// The labels are read on the worker, with the plan.
type branchPlacementReview struct {
	plan   git_commands.BranchPlacementPlan
	target string // the commit the branch will be at
	old    string // the branch's tip before a move; "" when it does not exist
}

func (flow *branchPlacementFlow) review(plan git_commands.BranchPlacementPlan) (branchPlacementReview, error) {
	review := branchPlacementReview{plan: plan}
	var err error
	if review.target, err = flow.commitLabel(plan.TargetOID()); err != nil {
		return branchPlacementReview{}, err
	}
	if plan.OldOID() != "" {
		if review.old, err = flow.commitLabel(plan.OldOID()); err != nil {
			return branchPlacementReview{}, err
		}
	}
	return review, nil
}

func (flow *branchPlacementFlow) commitLabel(oid string) (string, error) {
	subject, err := flow.git.Commit.GetCommitSubject(oid)
	if err != nil {
		return "", err
	}
	return presentation.CommitLabel(oid, subject), nil
}

func (flow *branchPlacementFlow) present(review branchPlacementReview, changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	plan := review.plan
	if plan.Action() == git_commands.BranchPlacementNoop {
		flow.c.Refresh(branchPlacementRefreshOptions())
		flow.c.Toast(fmt.Sprintf(flow.c.Tr.PlaceBranchAlreadyHere, plan.Name(), utils.ShortHash(plan.TargetOID())))
		return nil
	}
	if plan.Action() != git_commands.BranchPlacementCreate && plan.Action() != git_commands.BranchPlacementMove {
		return fmt.Errorf("invalid branch placement plan")
	}
	if plan.Action() == git_commands.BranchPlacementCreate && !changed {
		return flow.apply(plan) // the name prompt explicitly requested this creation
	}
	title := flow.c.Tr.PlaceBranchMoveTitle
	var prompt string
	if plan.Action() == git_commands.BranchPlacementCreate {
		title = flow.c.Tr.PlaceBranchCreateTitle
		prompt = fmt.Sprintf(flow.c.Tr.PlaceBranchCreateAgainPrompt, plan.Name(), review.target)
	} else {
		prompt = fmt.Sprintf(flow.c.Tr.PlaceBranchMovePrompt, plan.Name(), review.target) + "\n\n" +
			fmt.Sprintf(flow.c.Tr.PlaceBranchOldTipLine, plan.Name(), review.old)
		if line := helpers.MoveUnreachableLine(flow.c.Tr, plan.Unreachable()); line != "" {
			prompt += " " + line
		}
		prompt += "\n\n" + flow.c.Tr.PlaceBranchNoChangeLine
	}
	if changed {
		prompt = fmt.Sprintf(flow.c.Tr.PlaceBranchChangedNote, plan.Name()) + "\n\n" + prompt
	}
	flow.c.Confirm(types.ConfirmOpts{
		Title: title, Prompt: prompt,
		HandleConfirm: func() error { return flow.apply(plan) },
	})
	return nil
}

func (flow *branchPlacementFlow) apply(plan git_commands.BranchPlacementPlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	status := flow.c.Tr.PlaceBranchMovingStatus
	if plan.Action() == git_commands.BranchPlacementCreate {
		status = flow.c.Tr.PlaceBranchCreatingStatus
	}
	message := fmt.Sprintf(status, plan.Name())
	flow.c.LogAction(message)
	return flow.c.WithWaitingStatus(message, func(gocui.Task) error {
		err := flow.git.Branch.ApplyBranchPlacement(plan)
		if errors.Is(err, git_commands.ErrBranchPlacementChanged) {
			flow.c.OnUIThread(func() error { return flow.prepare(plan.Name(), true) })
			return nil
		}
		err = helpers.BranchPlacementRefusal(flow.c.HelperCommon, err)
		// Refresh on failure too: a post-commit protocol failure reports
		// uncertainty, so the markers must reflect Git's actual current state.
		refresh := branchPlacementRefreshOptions()
		if err == nil && flow.afterApply != nil {
			// Fork: ThenIfRepoUnchanged cannot return an error, so afterApply is queued
			// with OnUIThread, which shows any error it returns as other UI-thread errors.
			refresh.ThenIfRepoUnchanged = func() { flow.c.OnUIThread(flow.afterApply) }
		}
		flow.c.RefreshFromWorker(refresh)
		return err
	})
}

func branchPlacementRefreshOptions() types.RefreshOptions {
	return types.RefreshOptions{
		Scope:          []types.RefreshableView{types.BRANCHES, types.COMMITS, types.SUB_COMMITS, types.REFLOG},
		BatchUIUpdates: true, CommitSelection: types.KeepCommitSelectionByHash,
		BranchSelection: types.KeepBranchSelectionByName,
	}
}

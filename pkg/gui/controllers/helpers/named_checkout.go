package helpers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

func (self *RefsHelper) namedCheckoutItem(oid string) *types.MenuItem {
	flow := &namedCheckoutFlow{c: self.c, git: self.c.Git(), oid: oid}
	var disabled *types.DisabledReason
	if !git_commands.IsFullObjectID(oid) {
		disabled = &types.DisabledReason{Text: self.c.Tr.NamedCheckoutSelectCommit}
	}
	return &types.MenuItem{
		CommandID: "branch.checkout-at-selected-commit", Verb: "checkout",
		Label: self.c.Tr.CheckoutAsBranch, Tooltip: self.c.Tr.NamedCheckoutTooltip,
		Keys: menuKey('b'), OpensMenu: true, DisabledReason: disabled,
		OnPress: flow.begin,
	}
}

// Capture both the source and repository before the checkout menu opens. Never
// read a later selection or redirect a pending prompt to a different repository.
type namedCheckoutFlow struct {
	c                  *HelperCommon
	git                *commands.GitCommand
	oid                string
	validateRepository func() error
	// nameSuggestions overrides the branch-name suggestions of begin. Nil keeps
	// the upstream order of every branch name.
	nameSuggestions func() func(string) []*types.Suggestion
	// envVars are passed to the checkout command. Undo and redo set their reflog
	// action here.
	envVars []string
}

func (flow *namedCheckoutFlow) checkRepository() error {
	if flow.validateRepository != nil {
		return flow.validateRepository()
	}
	if flow.c.Git() != flow.git {
		return errors.New(flow.c.Tr.NamedCheckoutRepositoryChanged)
	}
	return nil
}

func (flow *namedCheckoutFlow) begin() error {
	if !git_commands.IsFullObjectID(flow.oid) {
		return errors.New(flow.c.Tr.NamedCheckoutSelectCommit)
	}
	if err := flow.checkRepository(); err != nil {
		return err
	}
	findSuggestions := flow.nameSuggestions
	if findSuggestions == nil {
		findSuggestions = NewSuggestionsHelper(flow.c).GetBranchNameSuggestionsFunc
	}
	flow.c.Prompt(types.PromptOpts{
		Title:               fmt.Sprintf(flow.c.Tr.NamedCheckoutNamePrompt, utils.ShortHash(flow.oid)),
		FindSuggestionsFunc: findSuggestions(),
		PreserveWhitespace:  true,
		AllowEditSuggestion: true,
		HandleConfirm:       flow.prepare,
	})
	return nil
}

// prepare snapshots the named destination for review. A fresh plan is
// presented with changed false: the user just named this destination.
func (flow *namedCheckoutFlow) prepare(name string) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	return flow.c.WithWaitingStatus(fmt.Sprintf(flow.c.Tr.NamedCheckoutWorkingStatus, name), func(gocui.Task) error {
		plan, err := flow.git.Branch.PrepareNamedCheckout(name, flow.oid)
		if err != nil {
			return namedCheckoutRefusal(flow.c, err)
		}
		review, err := flow.review(plan)
		if err != nil {
			return err
		}
		flow.c.OnUIThread(func() error { return flow.present(review, false) })
		return nil
	})
}

// namedCheckoutReview is a plan with the commit labels that its question shows.
// The labels are read on the worker, with the plan.
type namedCheckoutReview struct {
	plan   git_commands.NamedCheckoutPlan
	target string // the commit the branch will be at
	old    string // the branch's tip before a move; "" when the branch does not exist
}

func (flow *namedCheckoutFlow) review(plan git_commands.NamedCheckoutPlan) (namedCheckoutReview, error) {
	review := namedCheckoutReview{plan: plan}
	var err error
	if review.target, err = flow.commitLabel(plan.TargetOID()); err != nil {
		return namedCheckoutReview{}, err
	}
	if plan.DestinationExists() {
		if review.old, err = flow.commitLabel(plan.OldOID()); err != nil {
			return namedCheckoutReview{}, err
		}
	}
	return review, nil
}

func (flow *namedCheckoutFlow) commitLabel(oid string) (string, error) {
	subject, err := flow.git.Commit.GetCommitSubject(oid)
	if err != nil {
		return "", err
	}
	return presentation.CommitLabel(oid, subject), nil
}

func (flow *namedCheckoutFlow) present(review namedCheckoutReview, changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	plan := review.plan
	if !plan.MovesBranch() && !changed {
		// Accepting the literal name requested this create/attach explicitly.
		return flow.apply(plan)
	}
	title := flow.c.Tr.NamedCheckoutMoveTitle
	var question string
	var paragraphs []string
	switch {
	case !plan.DestinationExists():
		title = flow.c.Tr.NamedCheckoutCreateTitle
		question = fmt.Sprintf(flow.c.Tr.NamedCheckoutCreatePrompt, plan.Name(), review.target)
	case !plan.MovesBranch():
		title = flow.c.Tr.NamedCheckoutAttachTitle
		question = fmt.Sprintf(flow.c.Tr.NamedCheckoutAttachPrompt, plan.Name(), review.target)
	default:
		if plan.HeadRef() == "refs/heads/"+plan.Name() {
			question = fmt.Sprintf(flow.c.Tr.NamedCheckoutCurrentMovePrompt, plan.Name(), review.target)
		} else {
			question = fmt.Sprintf(flow.c.Tr.NamedCheckoutMovePrompt, plan.Name(), review.target)
		}
		oldTip := fmt.Sprintf(flow.c.Tr.NamedCheckoutOldTipLine, plan.Name(), review.old)
		if line := MoveUnreachableLine(flow.c.Tr, plan.Unreachable()); line != "" {
			oldTip += " " + line
		}
		paragraphs = append(paragraphs, oldTip)
		if plan.HeadRef() == "refs/heads/"+plan.Name() {
			paragraphs = append(paragraphs, flow.c.Tr.NamedCheckoutCurrentFilesLine)
		}
	}
	prompt := strings.Join(append([]string{question}, paragraphs...), "\n\n")
	if changed {
		prompt = fmt.Sprintf(flow.c.Tr.NamedCheckoutChangedNote, plan.Name()) + "\n\n" + prompt
	}
	flow.c.Confirm(types.ConfirmOpts{
		Title: title, Prompt: prompt,
		HandleConfirm: func() error { return flow.apply(plan) },
	})
	return nil
}

func (flow *namedCheckoutFlow) apply(plan git_commands.NamedCheckoutPlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	flow.c.LogAction(fmt.Sprintf(flow.c.Tr.NamedCheckoutApplyingStatus, plan.Name()))
	generation := flow.c.State().GetRepoGeneration()
	// Fork: unlike the upstream checkout helper, this flow never offers stash
	// or force. Buffer subsequent input until the changed checkout is refreshed.
	return flow.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: fmt.Sprintf(flow.c.Tr.NamedCheckoutApplyingStatus, plan.Name())}, func(task gocui.Task) error {
		follow := CaptureSubmodules(flow.c, flow.git, generation)
		err := flow.git.Branch.ApplyNamedCheckout(plan, flow.envVars...)
		if errors.Is(err, git_commands.ErrNamedCheckoutChanged) {
			// Prepare on this worker so the fresh warning is queued before the
			// blocking-status helper releases buffered input. Starting a second
			// worker from the UI would briefly replay keys against the old pane.
			fresh, prepareErr := flow.git.Branch.PrepareNamedCheckout(plan.Name(), flow.oid)
			if prepareErr != nil {
				flow.c.RefreshFromWorker(namedCheckoutFailureRefreshOptions())
				return namedCheckoutRefusal(flow.c, prepareErr)
			}
			review, reviewErr := flow.review(fresh)
			if reviewErr != nil {
				flow.c.RefreshFromWorker(namedCheckoutFailureRefreshOptions())
				return reviewErr
			}
			flow.c.OnUIThread(func() error { return flow.present(review, true) })
			return nil
		}
		err = namedCheckoutRefusal(flow.c, err)
		follow.Follow(task, err)
		// Fork: on success the pane the action started in keeps focus; the
		// checked-out branch and head commit are still selected in their panes.
		opts := namedCheckoutRefreshOptions()
		if err != nil {
			opts = namedCheckoutFailureRefreshOptions()
		}
		// A failed Git command can already have changed HEAD, index or files.
		// Refresh its actual result, preserve the failure, and never retry it.
		flow.c.RefreshFromWorker(opts)
		follow.Report()
		return err
	})
}

// namedCheckoutRefusal words a refusal because another worktree or an operation
// uses the branch. A checkout in another worktree also says that a branch can
// be checked out in only one worktree at a time. Other errors pass unchanged.
func namedCheckoutRefusal(c *HelperCommon, err error) error {
	var reserved git_commands.BranchReservedError
	if !errors.As(err, &reserved) {
		return err
	}
	text := BranchReservationText(c, "check out", reserved.Name, reserved.Reservation)
	if reserved.Reservation.Kind == "checkout" && !reserved.Reservation.Current {
		text += " " + c.Tr.BranchCheckedOutOnlyOnce
	}
	return errors.New(text)
}

func namedCheckoutRefreshOptions() types.RefreshOptions {
	return types.RefreshOptions{
		Scope: []types.RefreshableView{
			types.BRANCHES, types.COMMITS, types.SUB_COMMITS, types.FILES,
			types.REFLOG, types.WORKTREES, types.BISECT_INFO,
		},
		BatchUIUpdates: true, BranchSelection: types.SelectCheckedOutBranch,
		CommitSelection: types.SelectHeadCommit, SelectTopReflogCommit: true,
	}
}

func namedCheckoutFailureRefreshOptions() types.RefreshOptions {
	opts := namedCheckoutRefreshOptions()
	// Refresh HEAD's marker without discarding the target the user is inspecting.
	// Ordinary rejection has no checkout/reflog entry to jump to; a hook failure
	// may have completed checkout, but still must not silently navigate the user.
	opts.CommitSelection = types.KeepCommitSelectionByHash
	opts.SelectTopReflogCommit = false
	return opts
}

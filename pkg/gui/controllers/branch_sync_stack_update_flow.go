package controllers

import (
	"errors"
	"fmt"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

func (self *SyncController) reviewBranchStackUpdate(target *branchSyncTarget, info git_commands.BranchSyncInfo) error {
	return target.inspectStack(info, func(members []git_commands.BranchStackMember) error {
		if len(members) == 1 {
			target.c.Toast(fmt.Sprintf(target.c.Tr.BranchSyncStackUpdateNoMembers, target.source.name))
			return nil
		}
		batch := &branchStackUpdateFlow{target: target, members: members}
		return batch.reviewNext()
	})
}

type reviewedBranchUpdate struct {
	forward *git_commands.BranchFastForwardPlan
	current *git_commands.CurrentPullIntegrationPlan
}

func (plan reviewedBranchUpdate) name() string {
	if plan.forward != nil {
		return plan.forward.Name()
	}
	if plan.current != nil {
		return plan.current.Name()
	}
	return ""
}

func (plan reviewedBranchUpdate) sourceOID() string {
	if plan.forward != nil {
		return plan.forward.OldOID()
	}
	if plan.current != nil {
		return plan.current.SourceOID()
	}
	return ""
}

func (plan reviewedBranchUpdate) targetOID() string {
	if plan.forward != nil {
		return plan.forward.TargetOID()
	}
	if plan.current != nil {
		return plan.current.TargetOID()
	}
	return ""
}

func (plan reviewedBranchUpdate) check(target *branchSyncTarget) error {
	if (plan.forward == nil) == (plan.current == nil) {
		return errors.New("update review must contain exactly one prepared plan")
	}
	if plan.forward != nil {
		return helpers.BranchReservedRefusal(target.c.HelperCommon, "fast-forward", target.git.Sync.CheckBranchFastForward(*plan.forward))
	}
	_, err := target.git.Sync.CurrentPullIntegrationCommand(*plan.current)
	return err
}

type branchStackUpdateFlow struct {
	target  *branchSyncTarget
	members []git_commands.BranchStackMember
	plans   []reviewedBranchUpdate
	started bool
}

func (batch *branchStackUpdateFlow) reviewNext() error {
	if err := batch.target.checkRepository(); err != nil {
		return err
	}
	if batch.started || len(batch.members) == 0 || batch.members[0].Name != batch.target.source.name {
		return git_commands.ErrBranchSyncChanged
	}
	index := len(batch.plans)
	if index > len(batch.members) {
		return git_commands.ErrBranchSyncChanged
	}
	if index == len(batch.members) {
		return batch.reviewBatch()
	}
	member := batch.members[index]
	target := &branchSyncTarget{
		c: batch.target.c, git: batch.target.git, generation: batch.target.generation,
		source: branchSyncSource{name: member.Name, selected: index != 0 || batch.target.source.selected},
	}
	return target.inspect(func(info git_commands.BranchSyncInfo) error {
		if info.OID != member.OID {
			return git_commands.ErrBranchSyncChanged
		}
		flow := &branchSyncUpdateFlow{
			target: target, info: info, options: branchSyncUpdateDefaults(info), currentMode: info.HeadRef == info.FullRef,
		}
		flow.collector = &branchSyncUpdateCollector{
			context: fmt.Sprintf(target.c.Tr.BranchSyncStackUpdateContext, index+1, len(batch.members)),
			acceptForward: func(plan git_commands.BranchFastForwardPlan) error {
				return batch.accept(index, reviewedBranchUpdate{forward: &plan})
			},
			acceptCurrent: func(plan git_commands.CurrentPullIntegrationPlan) error {
				return batch.accept(index, reviewedBranchUpdate{current: &plan})
			},
		}
		return flow.menu()
	})
}

func (batch *branchStackUpdateFlow) accept(index int, plan reviewedBranchUpdate) error {
	if err := batch.target.checkRepository(); err != nil {
		return err
	}
	if (plan.forward == nil) == (plan.current == nil) {
		return git_commands.ErrBranchSyncChanged
	}
	if batch.started || index != len(batch.plans) || index >= len(batch.members) || plan.name() != batch.members[index].Name || plan.sourceOID() != batch.members[index].OID {
		return git_commands.ErrBranchSyncChanged
	}
	for _, previous := range batch.plans {
		if previous.name() == plan.name() || (previous.current != nil && plan.current != nil) {
			return git_commands.ErrBranchSyncChanged
		}
	}
	batch.plans = append(batch.plans, plan)
	return batch.reviewNext()
}

// Keep ref-only work before current-worktree integration, as described in the
// final approval. Review order alone never determines mutation order.
func (batch *branchStackUpdateFlow) executionOrder() []reviewedBranchUpdate {
	ordered := make([]reviewedBranchUpdate, 0, len(batch.plans))
	for _, plan := range batch.plans {
		if plan.forward != nil {
			ordered = append(ordered, plan)
		}
	}
	for _, plan := range batch.plans {
		if plan.current != nil {
			ordered = append(ordered, plan)
		}
	}
	return ordered
}

func (batch *branchStackUpdateFlow) hasCompleteReview() bool {
	if len(batch.plans) == 0 || len(batch.plans) != len(batch.members) || batch.members[0].Name != batch.target.source.name {
		return false
	}
	names := map[string]bool{}
	currentCount := 0
	for index, plan := range batch.plans {
		if (plan.forward == nil) == (plan.current == nil) || names[plan.name()] || plan.name() != batch.members[index].Name || plan.sourceOID() != batch.members[index].OID {
			return false
		}
		names[plan.name()] = true
		if plan.current != nil {
			currentCount++
		}
	}
	return currentCount <= 1
}

// planPrompt says what one branch of the batch will do. Its context line is added
// by the collector.
func (batch *branchStackUpdateFlow) planPrompt(plan reviewedBranchUpdate) string {
	tr := batch.target.c.Tr
	if plan.current != nil {
		flow := &branchSyncUpdateFlow{target: batch.target}
		prompt := flow.integrationReviewPrompt(*plan.current, true)
		if paths := plan.current.IgnoredFiles(); len(paths) == 1 {
			prompt += "\n\n" + tr.BranchSyncStackUpdateIgnoredOne
		} else if len(paths) > 1 {
			prompt += "\n\n" + fmt.Sprintf(tr.BranchSyncStackUpdateIgnoredMany, len(paths))
		}
		return prompt
	}
	if !plan.forward.NeedsUpdate() {
		return fmt.Sprintf(tr.BranchSyncAlreadyAhead, plan.name(), commitLabel(plan.targetOID(), plan.forward.TargetSubject()))
	}
	return fastForwardPrompt(tr, *plan.forward)
}

func (batch *branchStackUpdateFlow) reviewBatch() error {
	if err := batch.target.checkRepository(); err != nil {
		return err
	}
	if batch.started || !batch.hasCompleteReview() {
		return git_commands.ErrBranchSyncChanged
	}
	// The execute item leads so the reviewed action is selected; Cancel follows it.
	items := []*types.MenuItem{
		{CommandID: "branch.update-stack.execute", Verb: "update-stack", Label: batch.target.c.Tr.BranchSyncStackUpdateExecute, OnPress: batch.execute},
		{CommandID: "branch.update-stack.cancel", Verb: "cancel", Label: batch.target.c.Tr.Cancel, OnPress: batch.target.checkRepository},
	}
	for _, plan := range batch.executionOrder() {
		prompt := batch.planPrompt(plan)
		// Fork: the branch and the hashes are marked (fork_prompt_marks.go); the quotes are dropped.
		tr := batch.target.c.Tr
		var label string
		switch {
		case plan.current != nil:
			label = fmt.Sprintf(tr.BranchSyncStackUpdateCurrentLabel, plan.name(), pullMethodWord(tr, plan.current.Method()), utils.ShortHash(plan.targetOID())) + tr.BranchSyncStackUpdateCurrentLast
		case !plan.forward.NeedsUpdate():
			label = fmt.Sprintf(tr.BranchSyncStackUpdateNoopLabel, plan.name())
		default:
			label = fmt.Sprintf(tr.BranchSyncStackUpdateForwardLabel, plan.name(), utils.ShortHash(plan.sourceOID()), utils.ShortHash(plan.targetOID()))
		}
		items = append(items, &types.MenuItem{
			CommandID: "branch.update-stack.inspect-plan", Verb: "inspect", OpensMenu: true, Label: label, Tooltip: prompt,
			OnPress: func() error {
				if err := batch.target.checkRepository(); err != nil {
					return err
				}
				return batch.target.c.Menu(types.CreateMenuOptions{
					Title: fmt.Sprintf(batch.target.c.Tr.BranchSyncStackUpdateTitle, len(batch.members)), Prompt: prompt,
					Items:    []*types.MenuItem{{CommandID: "branch.update-stack.back", Verb: "back", Label: batch.target.c.Tr.Close, OpensMenu: true, OnPress: batch.reviewBatch}},
					OnCancel: batch.reviewBatch,
				})
			},
		})
	}
	return batch.target.c.Menu(types.CreateMenuOptions{
		Title: fmt.Sprintf(batch.target.c.Tr.BranchSyncStackUpdateTitle, len(batch.members)), Prompt: batch.target.c.Tr.BranchSyncStackUpdatePrompt,
		Items: items, HideCancel: true, OnCancel: batch.target.checkRepository,
	})
}

func (batch *branchStackUpdateFlow) execute() error {
	if err := batch.target.checkRepository(); err != nil {
		return err
	}
	if batch.started || !batch.hasCompleteReview() {
		return git_commands.ErrBranchSyncChanged
	}
	ordered := batch.executionOrder()
	offItems := []types.HasUrn{}
	var currentItem types.HasUrn
	for _, plan := range ordered {
		item := syncOperationItem(batch.target.git, plan.name())
		ordinary := &models.Branch{Name: plan.name()}
		if batch.target.c.State().GetItemOperation(item) != types.ItemOperationNone || batch.target.c.State().GetItemOperation(ordinary) != types.ItemOperationNone {
			return errors.New(batch.target.c.Tr.CantPullOrPushSameBranchTwice)
		}
		if plan.current != nil {
			currentItem = item
		} else {
			offItems = append(offItems, item)
		}
	}
	for _, item := range offItems {
		batch.target.c.State().SetItemOperation(item, types.ItemOperationPulling)
	}
	currentHeld := currentItem != nil
	if currentHeld {
		batch.target.c.State().SetItemOperation(currentItem, types.ItemOperationPulling)
	}
	releaseCurrent := func() {
		if currentHeld {
			batch.target.c.State().ClearItemOperation(currentItem)
			currentHeld = false
		}
	}
	clear := func() {
		for _, item := range offItems {
			batch.target.c.State().ClearItemOperation(item)
		}
		releaseCurrent()
	}
	batch.started = true
	err := batch.target.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: batch.target.c.Tr.BranchSyncStackUpdateStatus}, func(gocui.Task) error {
		defer clear()
		defer func() {
			if batch.target.checkRepository() == nil {
				batch.target.c.RefreshFromWorker(types.RefreshOptions{})
			}
		}()
		if err := batch.target.checkRepository(); err != nil {
			return err
		}
		for _, plan := range ordered {
			if err := plan.check(batch.target); err != nil {
				return fmt.Errorf(batch.target.c.Tr.BranchSyncStackUpdatePreflightFailed, plan.name(), err)
			}
		}
		advanced := []string{}
		for index, plan := range ordered {
			if err := batch.target.checkRepository(); err != nil {
				return stackStoppedError(batch.target.c.Tr, plan.name(), index == len(ordered)-1, advanced, err)
			}
			if plan.current != nil {
				// Release this phase's current flag before queuing terminal work.
				// Its executor claims its own flag; deferred cleanup must not clear it.
				releaseCurrent()
				completed := slices.Clone(advanced)
				batch.target.c.OnUIThread(func() error { return batch.integrateCurrent(*plan.current, completed) })
				return nil
			}
			if err := batch.target.git.Sync.ApplyBranchFastForward(*plan.forward); err != nil {
				return stackStoppedError(batch.target.c.Tr, plan.name(), index == len(ordered)-1, advanced, helpers.BranchReservedRefusal(batch.target.c.HelperCommon, "fast-forward", err))
			}
			if plan.forward.NeedsUpdate() {
				advanced = append(advanced, plan.name())
			}
		}
		if err := batch.target.checkRepository(); err != nil {
			return withUpdatedBranches(batch.target.c.Tr, advanced, err)
		}
		return nil
	})
	if err != nil {
		clear()
	}
	return err
}

func (batch *branchStackUpdateFlow) integrateCurrent(plan git_commands.CurrentPullIntegrationPlan, advanced []string) error {
	stopped := func(err error) error {
		var progress *branchUpdateProgressError
		if errors.As(err, &progress) && progress.batch == batch {
			return err
		}
		return &branchUpdateProgressError{
			batch: batch,
			cause: currentStoppedError(batch.target.c.Tr, plan.Name(), advanced, err),
		}
	}
	if err := batch.target.checkRepository(); err != nil {
		return stopped(err)
	}
	target := &branchSyncTarget{
		c: batch.target.c, git: batch.target.git, generation: batch.target.generation,
		source: branchSyncSource{name: plan.Name(), selected: true},
	}
	status := fmt.Sprintf(target.c.Tr.BranchSyncIntegrationStatus, plan.Name())
	if plan.Method() == git_commands.PullIntegrationFastForwardOnly {
		status = target.c.Tr.FastForwarding
	}
	return target.runReviewedIntegrationReporting(plan, status, nil, target.integrationSubprocessResult, stopped)
}

type branchUpdateProgressError struct {
	batch *branchStackUpdateFlow
	cause error
}

func (err *branchUpdateProgressError) Error() string { return err.cause.Error() }
func (err *branchUpdateProgressError) Unwrap() error { return err.cause }

package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// runReviewedIntegration executes an already reviewed, pinned integration.
// The native command runs through the UI terminal so interactive rebase and
// signing can use the terminal lifecycle. It never retries or changes the plan.
func (target *branchSyncTarget) runReviewedIntegration(
	plan git_commands.CurrentPullIntegrationPlan,
	onReviewRequired func(error) error,
	afterExecution func(error) error,
) error {
	return target.runReviewedIntegrationReporting(plan, onReviewRequired, afterExecution, nil)
}

// runReviewedIntegrationReporting executes a reviewed integration on a worker.
// A fast-forward-only plan runs Git in process on that worker, because it needs
// no terminal. Every other method hands the reviewed command to the UI terminal
// and completes it on a worker afterwards. Both routes share completeExecution.
// ErrBranchSyncChanged and ErrPullIgnoredApprovalRequired go back to the UI for
// review. reportFailure adds workflow progress to errors at asynchronous
// boundaries. It must be idempotent: synchronous worker dispatch can surface an
// already reported error through the outer dispatch result as well.
func (target *branchSyncTarget) runReviewedIntegrationReporting(
	plan git_commands.CurrentPullIntegrationPlan,
	onReviewRequired func(error) error,
	afterExecution func(error) error,
	reportFailure func(error) error,
) error {
	report := func(err error) error {
		if err != nil && reportFailure != nil {
			return reportFailure(err)
		}
		return err
	}
	if err := target.checkRepository(); err != nil {
		return report(err)
	}
	if plan.Name() != target.source.name {
		return report(utils.BugError("the integration plan for branch %q cannot run against captured branch %q", plan.Name(), target.source.name))
	}
	item := syncOperationItem(target.git, target.source.name)
	ordinary := &models.Branch{Name: target.source.name}
	if target.c.State().GetItemOperation(item) != types.ItemOperationNone || target.c.State().GetItemOperation(ordinary) != types.ItemOperationNone {
		return report(errors.New(target.c.Tr.CantPullOrPushSameBranchTwice))
	}
	fastForward := plan.Method() == git_commands.PullIntegrationFastForwardOnly
	waitingStatus := fmt.Sprintf(target.c.Tr.BranchSyncIntegrationStatus, plan.Name())
	if fastForward {
		waitingStatus = target.c.Tr.FastForwarding
	}
	target.c.State().SetItemOperation(item, types.ItemOperationPulling)
	active := true
	clear := func() {
		if active {
			target.c.State().ClearItemOperation(item)
			active = false
		}
	}
	refreshFromWorker := func() {
		if target.checkRepository() == nil {
			target.c.RefreshFromWorker(types.RefreshOptions{})
		}
	}
	refreshOnUI := func() {
		if target.checkRepository() == nil {
			target.c.Refresh(types.RefreshOptions{})
		}
	}
	finishWorker := func(err error) error {
		clear()
		refreshFromWorker()
		return report(err)
	}
	finishUI := func(err error) error {
		clear()
		refreshOnUI()
		return report(err)
	}
	reviewOnUI := func(reviewErr error) error {
		clear()
		refreshOnUI()
		if onReviewRequired == nil {
			return report(reviewErr)
		}
		if err := target.checkRepository(); err != nil {
			return report(errors.Join(reviewErr, err))
		}
		return report(onReviewRequired(reviewErr))
	}
	// The native outcome and the running error are shared by both routes.
	// completeExecution runs on a worker, after the native command has ended.
	var nativeErr, runErr error
	var follow *helpers.SubmoduleFollow
	captureSubmodules := func() {
		follow = helpers.CaptureSubmodules(target.c.HelperCommon, target.git, target.generation)
	}
	// completeExecution runs after Git, so its repository checks use the message
	// that does not claim the update was not made.
	completeExecution := func(task gocui.Task) error {
		if err := target.checkRepositoryAfterGit(); err != nil {
			return finishWorker(errors.Join(nativeErr, err))
		}
		if afterExecution != nil {
			runErr = afterExecution(runErr)
		}
		if err := target.checkRepositoryAfterGit(); err != nil {
			return finishWorker(errors.Join(nativeErr, runErr, err))
		}
		follow.Follow(task, errors.Join(nativeErr, runErr))
		result := finishWorker(runErr)
		follow.Report()
		return result
	}
	err := target.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: waitingStatus}, func(task gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return finishWorker(err)
		}
		cmd, err := target.git.Sync.CurrentPullIntegrationCommand(plan)
		if err != nil {
			if errors.Is(err, git_commands.ErrBranchSyncChanged) || errors.Is(err, git_commands.ErrPullIgnoredApprovalRequired) {
				if onReviewRequired == nil {
					return finishWorker(err)
				}
				clear()
				target.c.OnUIThread(func() error {
					return reviewOnUI(err)
				})
				return nil
			}
			return finishWorker(err)
		}
		if fastForward {
			// The worker has just validated the plan. Git runs here, with no
			// terminal handoff and no UI-thread gap for the state to change.
			if err := target.checkRepository(); err != nil {
				return finishWorker(err)
			}
			captureSubmodules()
			nativeErr = cmd.Run()
			runErr = nativeErr
			return completeExecution(task)
		}
		captureSubmodules()
		target.c.OnUIThread(func() error {
			if err := target.checkRepository(); err != nil {
				return finishUI(err)
			}
			// Only the bounded handoff check runs here. The worker has already
			// prepared and verified the full plan, and repeating that on the UI thread
			// would block it. HEAD and the branch can move while callbacks queue, so
			// the handoff check confirms them; a change requires review.
			cmd, err := target.git.Sync.CurrentPullIntegrationHandoffCommand(plan)
			if err != nil {
				if errors.Is(err, git_commands.ErrBranchSyncChanged) || errors.Is(err, git_commands.ErrPullIgnoredApprovalRequired) {
					return reviewOnUI(err)
				}
				return finishUI(err)
			}
			// A merge or rebase that ends in conflicts is presented by the app, so
			// it returns without the prompt.
			_, runErr = target.c.RunSubprocess(target.git.Rebase.ReturnToAppOnConflict(cmd))
			nativeErr = runErr
			dispatchErr := target.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: waitingStatus}, completeExecution)
			if dispatchErr != nil {
				return finishUI(errors.Join(runErr, dispatchErr))
			}
			return nil
		})
		return nil
	})
	if err != nil {
		clear()
		refreshOnUI()
	}
	return report(err)
}

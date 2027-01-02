package controllers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// branchSyncAction is the action that a target runs. Messages about a target
// that stopped name it, so that they say what did not happen. The zero value
// is unspecified, for targets whose messages name no action.
type branchSyncAction uint8

const (
	branchSyncActionUnspecified branchSyncAction = iota
	branchSyncActionPush
	branchSyncActionUpdate
	branchSyncActionFastForward
	branchSyncActionTrack
)

type branchSyncTarget struct {
	c          *ControllerCommon
	git        *commands.GitCommand
	generation int
	source     branchSyncSource
	action     branchSyncAction
}

func newBranchSyncTarget(c *ControllerCommon, source branchSyncSource) *branchSyncTarget {
	return &branchSyncTarget{c: c, git: c.Git(), generation: c.State().GetRepoGeneration(), source: source}
}

// checkRepository reports whether the repository changed since the target was
// captured, before Git runs for the action.
func (target *branchSyncTarget) checkRepository() error {
	if target.c.Git() != target.git || target.c.State().GetRepoGeneration() != target.generation {
		return target.repositoryChangedError()
	}
	return nil
}

// checkRepositoryAfterGit is checkRepository for a check made once Git has run.
// Then the update may have happened, so the message does not say it did not.
func (target *branchSyncTarget) checkRepositoryAfterGit() error {
	if target.c.Git() != target.git || target.c.State().GetRepoGeneration() != target.generation {
		return fmt.Errorf(target.c.Tr.BranchSyncRepositoryChangedAfterGit, target.source.name, target.source.name)
	}
	return nil
}

func (target *branchSyncTarget) repositoryChangedError() error {
	switch target.action {
	case branchSyncActionPush:
		return fmt.Errorf(target.c.Tr.BranchSyncRepositoryChangedPush, target.source.name)
	case branchSyncActionUpdate:
		return fmt.Errorf(target.c.Tr.BranchSyncRepositoryChangedUpdate, target.source.name)
	case branchSyncActionFastForward:
		return errors.New(target.c.Tr.BranchSyncRepositoryChangedFastForward)
	case branchSyncActionTrack:
		return fmt.Errorf(target.c.Tr.BranchTrackingRepositoryChanged, target.source.name)
	default:
		return errors.New(target.c.Tr.BranchSyncRepositoryChanged)
	}
}

func (target *branchSyncTarget) noLongerCurrentError() error {
	switch target.action {
	case branchSyncActionPush:
		return fmt.Errorf(target.c.Tr.BranchSyncNoLongerCurrentPush, target.source.name)
	case branchSyncActionUpdate:
		return fmt.Errorf(target.c.Tr.BranchSyncNoLongerCurrentUpdate, target.source.name)
	default:
		return fmt.Errorf(target.c.Tr.BranchSyncNoLongerCurrent, target.source.name)
	}
}

func (target *branchSyncTarget) noCommitsError() error {
	switch target.action {
	case branchSyncActionPush:
		return fmt.Errorf(target.c.Tr.BranchSyncNoCommitsPush, target.source.name)
	case branchSyncActionUpdate:
		return fmt.Errorf(target.c.Tr.BranchSyncNoCommitsUpdate, target.source.name)
	default:
		return fmt.Errorf(target.c.Tr.BranchSyncNoCommits, target.source.name)
	}
}

// inspectingMessage says what the inspection of a push or an update reads. For other
// targets it only names the branch.
func (target *branchSyncTarget) inspectingMessage() string {
	if target.action == branchSyncActionUnspecified {
		return fmt.Sprintf(target.c.Tr.BranchSyncCheckingBranch, target.source.name)
	}
	return fmt.Sprintf(target.c.Tr.BranchSyncReadingTracking, target.source.name)
}

func (target *branchSyncTarget) inspect(callback func(git_commands.BranchSyncInfo) error) error {
	return target.inspectWithInputGuard(false, callback)
}

func (target *branchSyncTarget) inspectWithInputGuard(block bool, callback func(git_commands.BranchSyncInfo) error) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	return target.wait(block, target.inspectingMessage(), func(gocui.Task) error {
		if err := target.checkRepository(); err != nil {
			return err
		}
		info, err := target.git.Sync.InspectBranchSync(target.source.name)
		if errors.Is(err, git_commands.ErrBranchHasNoCommits) {
			return target.noCommitsError()
		}
		if err != nil {
			return err
		}
		if !target.source.selected && info.HeadRef != info.FullRef {
			return target.noLongerCurrentError()
		}
		target.c.OnUIThread(func() error {
			if err := target.checkRepository(); err != nil {
				return err
			}
			return callback(info)
		})
		return nil
	})
}

type branchSyncOperationItem struct{ urn string }

func (item branchSyncOperationItem) URN() string { return item.urn }

func syncOperationItem(git *commands.GitCommand, branchName string) types.HasUrn {
	return branchSyncOperationItem{urn: "fork:branch-sync:" + git.RepoPaths.WorktreePath() + "\x00" + branchName}
}

// withOperation and its variants take the progress text already formatted.
func (target *branchSyncTarget) withOperation(operation types.ItemOperation, message string, run func(gocui.Task) error) error {
	return target.withOperationInputGuard(operation, message, false, run)
}

func (target *branchSyncTarget) withOperationInputGuard(operation types.ItemOperation, message string, block bool, run func(gocui.Task) error) error {
	return target.withOperationThen(operation, message, block, run, nil)
}

// withOperationThen calls then, on the worker, after a successful run once the
// branch is no longer marked busy, so that then can start its next operation.
func (target *branchSyncTarget) withOperationThen(operation types.ItemOperation, message string, block bool, run func(gocui.Task) error, then func()) error {
	if err := target.checkRepository(); err != nil {
		return err
	}
	item := syncOperationItem(target.git, target.source.name)
	ordinary := &models.Branch{Name: target.source.name}
	if target.c.State().GetItemOperation(item) != types.ItemOperationNone || target.c.State().GetItemOperation(ordinary) != types.ItemOperationNone {
		return errors.New(target.c.Tr.CantPullOrPushSameBranchTwice)
	}
	// Mark synchronously on the UI thread, before the worker is dispatched.
	target.c.State().SetItemOperation(item, operation)
	err := target.wait(block, message, func(task gocui.Task) (err error) {
		// Deferred first, so that it runs after the flag is cleared.
		defer func() {
			if err == nil && then != nil {
				then()
			}
		}()
		defer target.c.State().ClearItemOperation(item)
		defer func() {
			if target.c.Git() == target.git && target.c.State().GetRepoGeneration() == target.generation {
				target.c.RefreshFromWorker(types.RefreshOptions{})
			}
		}()
		if err := target.checkRepository(); err != nil {
			return err
		}
		return run(task)
	})
	if err != nil {
		target.c.State().ClearItemOperation(item)
	}
	return err
}

func (target *branchSyncTarget) wait(block bool, message string, run func(gocui.Task) error) error {
	if block {
		return target.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: message, DiscardBufferedInput: true}, run)
	}
	return target.c.WithWaitingStatus(message, run)
}

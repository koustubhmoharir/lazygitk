package helpers

import (
	"errors"
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

func (review *capturedMergeReview) execute(plan git_commands.BranchActionMergePlan) error {
	if err := review.check(); err != nil {
		return err
	}
	review.started = true
	repository := review.flow.repository
	c := repository.c
	c.LogAction(c.Tr.Actions.Merge)
	status := c.Tr.MergingStatus
	if plan.Mode() == git_commands.BranchActionMergeAllowFF {
		status = c.Tr.FastForwarding
	}
	return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: status}, func(task gocui.Task) error {
		if err := repository.checkRepository(); err != nil {
			return err
		}
		cmd, err := repository.git.Branch.BranchActionMergeCommand(plan)
		if err != nil {
			c.OnUIThread(func() error {
				if err := repository.checkRepository(); err != nil {
					return err
				}
				c.Refresh(capturedRebaseRefreshOptions(false))
				return nil
			})
			return review.flow.refusal(err)
		}
		review.follow = CaptureSubmodules(c, repository.git, repository.generation)
		if plan.Mode() == git_commands.BranchActionMergeAllowFF {
			// A fast-forward-only merge needs no terminal, so Git runs on this worker.
			if err := repository.checkRepository(); err != nil {
				return err
			}
			return review.finish(task, cmd.Run())
		}
		c.OnUIThread(func() error { return review.runMergeTerminal(plan, cmd) })
		return nil
	})
}

// runMergeTerminal runs the merge command that the worker built from the reviewed
// plan. The UI thread only confirms the handoff, so the review is not repeated here.
func (review *capturedMergeReview) runMergeTerminal(plan git_commands.BranchActionMergePlan, cmd *oscommands.CmdObj) error {
	repository := review.flow.repository
	if err := repository.checkRepository(); err != nil {
		return err
	}
	if err := repository.git.Branch.ConfirmBranchActionMergeHandoff(plan); err != nil {
		repository.c.Refresh(capturedRebaseRefreshOptions(false))
		return review.flow.refusal(err)
	}
	_, result := repository.c.RunSubprocess(repository.git.Rebase.ReturnToAppOnConflict(cmd))
	if err := repository.checkRepository(); err != nil {
		return errors.Join(result, err)
	}
	err := repository.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: repository.c.Tr.MergingStatus}, func(task gocui.Task) error {
		if err := repository.checkRepository(); err != nil {
			return errors.Join(result, err)
		}
		if result == nil && plan.Mode() == git_commands.BranchActionMergeSquashAndCommit {
			commit, needed, err := repository.git.Branch.PrepareBranchActionSquashCommit(plan, review.commitOptions)
			if err != nil {
				return review.finish(task, err)
			}
			if needed {
				cmd, err := repository.git.Branch.BranchActionSquashCommitCommand(commit)
				if err != nil {
					return review.finish(task, review.flow.refusal(err))
				}
				repository.c.OnUIThread(func() error { return review.runCommitTerminal(commit, cmd) })
				return nil
			}
		}
		return review.finish(task, result)
	})
	if err != nil {
		repository.c.Refresh(capturedRebaseRefreshOptions(false))
		return errors.Join(result, err)
	}
	return nil
}

// runCommitTerminal runs the squash commit that the worker built from the reviewed
// plan. The UI thread only confirms that the index and branch are still the reviewed
// ones.
func (review *capturedMergeReview) runCommitTerminal(plan git_commands.BranchActionSquashCommitPlan, cmd *oscommands.CmdObj) error {
	repository := review.flow.repository
	if err := repository.checkRepository(); err != nil {
		return err
	}
	if err := repository.git.Branch.ConfirmBranchActionSquashCommitHandoff(plan); err != nil {
		repository.c.Refresh(capturedRebaseRefreshOptions(false))
		return review.flow.refusal(err)
	}
	_, result := repository.c.RunSubprocess(repository.git.Rebase.ReturnToAppOnConflict(cmd))
	if err := repository.checkRepository(); err != nil {
		return errors.Join(result, err)
	}
	err := repository.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: repository.c.Tr.MergingStatus}, func(task gocui.Task) error {
		return review.finish(task, result)
	})
	if err != nil {
		repository.c.Refresh(capturedRebaseRefreshOptions(false))
		return errors.Join(result, err)
	}
	return nil
}

// A conflict is not a successful squash. Native failures, including signing or
// hook failures after partial writes, always stop the automatic commit phase.
func (review *capturedMergeReview) finish(task gocui.Task, result error) error {
	repository := review.flow.repository
	if err := repository.checkRepository(); err != nil {
		return errors.Join(result, err)
	}
	merging, inspectionErr := repository.git.Status.IsInMergeState()
	var unmerged bool
	if inspectionErr == nil {
		unmerged, inspectionErr = repository.git.Rebase.HasUnmergedFiles()
	}
	result = errors.Join(result, inspectionErr)
	if err := repository.checkRepository(); err != nil {
		return errors.Join(result, err)
	}
	review.follow.Follow(task, result)
	repository.c.OnUIThread(func() error {
		if err := repository.checkRepository(); err != nil {
			return err
		}
		c := repository.c
		if inspectionErr == nil {
			c.State().GetRepoState().SetMergeOrRebaseStartedInLazygit(merging)
		}
		opts := capturedRebaseRefreshOptions(result == nil)
		opts.Then = func() error {
			if err := repository.checkRepository(); err != nil {
				return err
			}
			if unmerged && inspectionErr == nil {
				return review.conflicts(merging)
			}
			return nil
		}
		c.Refresh(opts)
		return nil
	})
	review.follow.Report()
	if unmerged && inspectionErr == nil {
		return nil // Show actual conflict state after refresh; do not commit.
	}
	return result
}

func (review *capturedMergeReview) conflicts(merging bool) error {
	repository := review.flow.repository
	if err := repository.checkRepository(); err != nil {
		return err
	}
	c := repository.c
	items := []*types.MenuItem{{
		CommandID: "conflict.view", Verb: "view-conflicts", Label: c.Tr.ViewConflictsMenuItem,
		OnPress: func() error {
			if err := repository.checkRepository(); err != nil {
				return err
			}
			c.Context().Push(c.Contexts().Files, types.OnFocusOpts{})
			return nil
		},
	}, review.abortItem(merging)}
	prompt := ""
	if !merging {
		prompt = c.Tr.BranchActionMergeSquashConflicts
	}
	return c.Menu(types.CreateMenuOptions{Title: c.Tr.FoundConflictsTitle, Prompt: prompt, HideCancel: true, Items: items, OnCancel: repository.checkRepository})
}

// abortItem aborts the merge or the squash that stopped at conflicts. Both
// abort the same way: check first, then run the command the check returns.
func (review *capturedMergeReview) abortItem(merging bool) *types.MenuItem {
	repository := review.flow.repository
	c := repository.c
	label := "squash merge"
	if merging {
		label = "merge"
	}
	abortStarted := false
	return &types.MenuItem{
		CommandID: "operation.abort", Verb: "abort", Label: fmt.Sprintf(c.Tr.AbortMenuItem, label), Keys: menuKey('a'),
		OnPress: func() error {
			if err := repository.checkRepository(); err != nil {
				return err
			}
			if abortStarted {
				return git_commands.ErrBranchActionChanged
			}
			abortStarted = true
			return c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: c.Tr.MergingStatus}, func(task gocui.Task) error {
				if err := repository.checkRepository(); err != nil {
					return err
				}
				cmd, err := review.abortCommand(merging)
				if err != nil {
					return err
				}
				if err := repository.checkRepository(); err != nil {
					return err
				}
				// An abort restores the old HEAD; there is nothing to follow.
				review.follow = nil
				err = cmd.Run()
				if !merging {
					err = squashAbortError(c, err)
				}
				return review.finish(task, err)
			})
		},
	}
}

func (review *capturedMergeReview) abortCommand(merging bool) (*oscommands.CmdObj, error) {
	repository := review.flow.repository
	if !merging {
		return repository.git.Status.SquashMergeAbortCommand()
	}
	if err := repository.git.Branch.CheckBranchActionMergeInProgress(review.plan); err != nil {
		return nil, err
	}
	return repository.git.Rebase.GenericMergeOrRebaseActionCmdObj("merge", "abort").
		SetWd(repository.git.RepoPaths.WorktreePath()).DisableLockRetries(), nil
}

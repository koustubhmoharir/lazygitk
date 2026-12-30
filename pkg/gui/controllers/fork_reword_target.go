package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: a reword captures its target when it starts, as every history rewrite does (see
// fork_history_target.go). Both submit paths verify that capture before any write, and then act
// only on the captured targets. Upstream's handleReword and switchFromCommitMessagePanelToEditor
// read the live commits and selection when the message was submitted, so a commit that moved
// while the box was open was rewritten instead. The integration point is LocalCommitsController.reword.
type rewordTarget struct {
	lc *LocalCommitsController
	*historyTarget
}

func (self *LocalCommitsController) captureRewordTarget(commit *models.Commit) (*rewordTarget, error) {
	target, err := captureHistoryTarget(self.c, commit.Hash())
	if err != nil {
		return nil, err
	}
	return &rewordTarget{lc: self, historyTarget: target}, nil
}

// submit is the panel's OnConfirm.
func (target *rewordTarget) submit(summary string, description string) error {
	// Fork: see TakeCommitMessageSubmitReporter. It is called only after a success.
	reportSuccess := target.lc.c.Helpers().Commits.TakeCommitMessageSubmitReporter()
	if err := target.verify(); err != nil {
		return target.refuse(err)
	}
	if target.targets.TargetsHead() {
		return target.lc.c.Helpers().GPG.WithGpgHandling(target.git.Commit.RewordLastCommit(summary, description),
			git_commands.CommitGpgSign,
			target.lc.c.Tr.RewordingStatus,
			target.lc.c.Tr.RewordFailedAction,
			// Fork: the reword has succeeded.
			func() error {
				reportSuccess()
				return nil
			}, nil)
	}

	return target.lc.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{
		Message:              target.lc.c.Tr.RewordingStatus,
		HideWorkingTreeState: true,
	}, func(gocui.Task) error {
		// Fork: the rebase start is reviewed for ignored files; see fork_rebase_ignored_review.go.
		// The target is verified again inside each attempt, so an approval given later never
		// rewrites a commit that has moved since.
		rebaseStarted := false
		return runWithIgnoredRebaseReview(target.lc.c, func(rebase *git_commands.RebaseCommands) error {
			// The rebase is the write, so verify again on the worker just before it.
			if err := target.verify(); err != nil {
				return err
			}
			rebaseStarted = true
			return rebase.RewordCommit(target.targets.Commits, 0, summary, description)
		}, func(err error) error {
			if err != nil {
				// Fork: the rebase may be left stopped, and the text is kept as a draft. Refresh
				// first, as on success, so that the model shows the stopped rebase before input
				// is released; see fork_reword_failure.go. A verification refusal starts nothing.
				target.lc.c.RefreshFromWorker(types.RefreshOptions{})
				if rebaseStarted {
					return target.lc.rewordFailure(err)
				}
				return err
			}
			// Fork: the reword has succeeded.
			reportSuccess()
			target.lc.c.RefreshFromWorker(types.RefreshOptions{})
			return nil
		})
	})
}

// switchToEditor is the panel's OnSwitchToEditor. The text it is given is the file the
// editor opens for the message.
func (target *rewordTarget) switchToEditor(filepath string) error {
	// Fork: see TakeCommitMessageSubmitReporter. Called only once the editor is about
	// to get the text, so a refusal or a failed rebase start keeps the draft.
	reportSuccess := target.lc.c.Helpers().Commits.TakeCommitMessageSubmitReporter()
	if err := target.verify(); err != nil {
		return target.refuse(err)
	}
	if target.targets.TargetsHead() {
		reportSuccess()
		return target.lc.c.RunSubprocessAndRefresh(
			target.git.Commit.RewordLastCommitInEditorWithMessageFileCmdObj(filepath).ReturnWithoutPrompt(nil))
	}

	// Fork: the rebase start is reviewed for ignored files, and the editor and the continue
	// run after the review on the UI thread, which the subprocess needs.
	return runWithIgnoredRebaseReview(target.lc.c, func(rebase *git_commands.RebaseCommands) error {
		if err := target.verify(); err != nil {
			return err
		}
		return rebase.BeginInteractiveRebaseForCommit(target.targets.Commits, 0, false)
	}, func(err error) error {
		if err != nil {
			return err
		}
		reportSuccess()
		target.lc.c.OnUIThread(func() error {
			// now the selected commit should be our head so we'll amend it with the new message
			err := target.lc.c.RunSubprocessAndRefresh(
				target.git.Commit.RewordLastCommitInEditorWithMessageFileCmdObj(filepath).ReturnWithoutPrompt(nil))
			if err != nil {
				return err
			}

			err = target.git.Rebase.ContinueRebase()
			if err != nil {
				return err
			}

			target.lc.c.Refresh(types.RefreshOptions{})
			return nil
		})
		return nil
	})
}

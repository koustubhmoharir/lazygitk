package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

// Fork: c n cherry-picks and g v n reverts without committing, so that the changes are staged
// for the user to review and commit. c n extends the flow of c p (fork_cherry_pick.go), and g v
// n is offered where g v c is. Git's side is in git_commands/fork_no_commit.go. Whatever the
// command leaves, there is nothing to continue: a conflict is resolved and committed as usual.

func forkCherryPickNoCommitBinding(c *ControllerCommon) *types.Binding {
	return &types.Binding{
		CommandID: "commit.cherry-pick-no-commit", Verb: "cherry-pick", Description: c.Tr.CherryPickNoCommitTitle, OpensMenu: true,
		Handler:           func() error { return beginForkCherryPickMode(c, true) },
		GetDisabledReason: func() *types.DisabledReason { return forkCherryPickNoCommitDisabledReason(c) },
	}
}

func forkCherryPickNoCommitDisabledReason(c *ControllerCommon) *types.DisabledReason {
	if reason := forkCherryPickDisabledReason(c); reason != nil {
		return reason
	}
	return noCommitOperationRefusal(c)
}

// noCommitOperationRefusal says why a cherry-pick or revert without committing can't start, or
// returns nil. During a merge, rebase, cherry-pick or revert, its --quit could remove the state
// of that operation. Git itself refuses while files are unmerged, which they also are after an
// earlier c n stopped on a conflict.
func noCommitOperationRefusal(c *ControllerCommon) *types.DisabledReason {
	if state := c.Model().WorkingTreeStateAtLastCommitRefresh; !state.None() {
		return &types.DisabledReason{Text: fmt.Sprintf(c.Tr.NoCommitNotDuringOperation, state.CommandName())}
	}
	if lo.SomeBy(c.Model().Files, func(file *models.File) bool { return file.HasMergeConflicts }) {
		return &types.DisabledReason{Text: c.Tr.ResolveConflictsFirst}
	}
	return nil
}

// noCommitOperationError is noCommitOperationRefusal for the repository as it is now, which
// a run checks before it starts.
func noCommitOperationError(c *ControllerCommon) error {
	state := c.Git().Status.WorkingTreeState()
	if state.None() {
		return nil
	}
	return fmt.Errorf(c.Tr.NoCommitNotDuringOperation, state.CommandName())
}

// runWithoutCommit runs the pick that stages its changes, on the worker, and shows what it left
// on the UI thread. cmd is the command that CherryPickCommand prepared for the reviewed plan.
func (flow *forkCherryPickFlow) runWithoutCommit(cmd *oscommands.CmdObj, plan git_commands.CherryPickPlan) error {
	if err := noCommitOperationError(flow.c); err != nil {
		return err
	}
	flow.c.LogAction(flow.c.Tr.Actions.CherryPick)
	result, err := flow.git.Rebase.RunWithoutCommit(cmd, git_commands.NoCommitCherryPick, noCommitCommitsOfPlan(plan))
	if err != nil {
		return err
	}
	if err := flow.checkRepositoryAfterRun(); err != nil {
		return err
	}
	flow.c.OnUIThread(func() error {
		return finishNoCommit(flow.c, flow.c.Tr.CherryPickNoCommitTitle, result, flow.clearPickedSelection)
	})
	return nil
}

func noCommitCommitsOfPlan(plan git_commands.CherryPickPlan) []git_commands.NoCommitCommit {
	commits := plan.Commits()
	requested := make([]git_commands.NoCommitCommit, len(commits))
	for i, commit := range commits {
		requested[i] = git_commands.NoCommitCommit{Hash: commit.OID, Subject: commit.Subject}
	}
	return requested
}

// revertWithoutCommitBinding is g v n, which has the selection rules of g v c.
func (self *LocalCommitsController) revertWithoutCommitBinding() *types.Binding {
	return &types.Binding{
		CommandID:         "commit.revert-no-commit",
		Verb:              "revert",
		Description:       self.c.Tr.RevertNoCommitTitle,
		Handler:           self.withItemsRange(self.revertWithoutCommit),
		GetDisabledReason: self.require(self.itemRangeSelected(), func() *types.DisabledReason { return noCommitOperationRefusal(self.c) }),
	}
}

// revertWithoutCommit asks about reverting the commits, in the order they are listed, which is
// the order Git reverts them in. Then it runs the revert, on the worker.
func (self *LocalCommitsController) revertWithoutCommit(commits []*models.Commit, _, _ int) error {
	lines := make([]string, len(commits))
	for i, commit := range commits {
		lines[i] = fmt.Sprintf("%d. %s %s", i+1, promptmark.Hash(commit.Hash()), commit.Name)
	}
	hashes := lo.Map(commits, func(c *models.Commit, _ int) string { return c.Hash() })
	requested := lo.Map(commits, func(c *models.Commit, _ int) git_commands.NoCommitCommit {
		return git_commands.NoCommitCommit{Hash: c.Hash(), Subject: c.Name}
	})
	isMerge := lo.SomeBy(commits, func(c *models.Commit) bool { return c.IsMerge() })

	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.RevertNoCommitTitle,
		Prompt: fmt.Sprintf(self.c.Tr.RevertNoCommitPrompt, strings.Join(lines, "\n")),
		HandleConfirm: func() error {
			return self.runRevertWithoutCommit(hashes, isMerge, requested)
		},
	})
	return nil
}

func (self *LocalCommitsController) runRevertWithoutCommit(hashes []string, isMerge bool, requested []git_commands.NoCommitCommit) error {
	return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{
		Message:              self.c.Tr.RevertingStatus,
		HideWorkingTreeState: true,
	}, func(gocui.Task) error {
		if err := noCommitOperationError(self.c); err != nil {
			return err
		}
		self.c.LogAction(self.c.Tr.RevertNoCommitTitle)
		cmd := self.c.Git().Commit.RevertWithoutCommit(hashes, isMerge)
		result, err := self.c.Git().Commit.RunWithoutCommit(cmd, git_commands.NoCommitRevert, requested)
		if err != nil {
			return err
		}
		self.c.OnUIThread(func() error {
			return finishNoCommit(self.c, self.c.Tr.RevertNoCommitTitle, result, func() error {
				clearCommitSelectionIfUnchanged(self.c, self.context(), hashes)
				return nil
			})
		})
		return nil
	})
}

// finishNoCommit shows what a cherry-pick or revert without committing left, and gives Files the
// focus, after the repository is refreshed. onApplied runs when every commit was applied.
func finishNoCommit(c *ControllerCommon, title string, result git_commands.NoCommitResult, onApplied func() error) error {
	c.Refresh(types.RefreshOptions{})
	c.Context().Push(c.Contexts().Files, types.OnFocusOpts{})
	switch {
	case result.Conflicts:
		stopped := result.NotApplied[0]
		c.Alert(c.Tr.NoCommitConflictTitle, fmt.Sprintf(c.Tr.NoCommitConflict, promptmark.Hash(utils.ShortHash(stopped.Hash)), stopped.Subject)+noCommitNotAppliedList(c.Tr, result.NotApplied[1:]))
	case result.Stopped:
		c.Alert(title, noCommitStoppedMessage(c.Tr, result))
	case result.IndexChanged:
		c.Toast(c.Tr.NoCommitStaged)
	default:
		c.Toast(c.Tr.NoCommitNothingChanged)
	}
	if result.Stopped {
		return nil
	}
	return onApplied()
}

// noCommitStoppedMessage says what a command that was refused or stopped left undone.
func noCommitStoppedMessage(tr *i18n.TranslationSet, result git_commands.NoCommitResult) string {
	if result.Applied == 0 {
		return fmt.Sprintf(tr.NoCommitRefusedFirst, result.GitSaid)
	}
	stopped := result.NotApplied[0]
	return fmt.Sprintf(tr.NoCommitRefusedLater, promptmark.Hash(utils.ShortHash(stopped.Hash)), stopped.Subject, result.GitSaid) + noCommitNotAppliedList(tr, result.NotApplied[1:])
}

// noCommitNotAppliedList lists the commits after the one that stopped, which were not applied.
func noCommitNotAppliedList(tr *i18n.TranslationSet, commits []git_commands.NoCommitCommit) string {
	if len(commits) == 0 {
		return ""
	}
	lines := make([]string, len(commits))
	for i, commit := range commits {
		lines[i] = promptmark.Hash(utils.ShortHash(commit.Hash)) + " " + commit.Subject
	}
	return "\n\n" + tr.NoCommitNotApplied + "\n" + strings.Join(lines, "\n")
}

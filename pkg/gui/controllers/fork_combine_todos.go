package controllers

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// Fork: g c in a paused rebase combines the commits that are still to be replayed. It edits
// the todo list only: the combined commit takes the place of the oldest selected todo, and
// Git combines the others into it when the rebase reaches it (see git_commands.ApplyCombineTodos).
// Outside a rebase, g c works as before; see beginCombineSelected in fork_combine.go.

// beginCombineTodos reviews and then combines the given commits of the paused rebase. Every
// refusal is returned before anything is asked.
func beginCombineTodos(c *ControllerCommon, hashes []string) error {
	state := c.Model().WorkingTreeStateAtLastCommitRefresh
	if state.CherryPicking || state.Reverting {
		return errors.New(c.Tr.CombineNotDuringCherryPickOrRevert)
	}
	if c.Git().Config.NeedsGpgSubprocessForCommit() {
		return errors.New(c.Tr.CombineTodosDisabledForGPG)
	}
	flow := &forkCombineTodosFlow{c: c, git: c.Git(), generation: c.State().GetRepoGeneration(), hashes: slices.Clone(hashes)}
	return flow.prepare()
}

type forkCombineTodosFlow struct {
	c          *ControllerCommon
	git        *commands.GitCommand
	generation int
	hashes     []string
	draft      string
	started    bool
}

func (flow *forkCombineTodosFlow) checkRepository() error {
	if flow.c.Git() != flow.git || flow.c.State().GetRepoGeneration() != flow.generation {
		return errors.New(flow.c.Tr.CombineRepositoryChanged)
	}
	return nil
}

func (flow *forkCombineTodosFlow) prepare() error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	return flow.c.WithWaitingStatus(flow.c.Tr.CombineChecking, func(gocui.Task) error {
		plan, err := flow.git.Rebase.PrepareCombineTodos(slices.Clone(flow.hashes))
		if err != nil {
			return flow.translateError(err)
		}
		flow.c.OnUIThread(func() error { return flow.review(plan) })
		return nil
	})
}

func (flow *forkCombineTodosFlow) review(plan git_commands.CombineTodosPlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	messages := plan.Messages()
	lines := make([]string, 0, len(messages))
	for i, hash := range plan.Hashes() {
		subject, _, _ := strings.Cut(messages[i], "\n")
		lines = append(lines, reviewedCommitLine(i, len(plan.Hashes()), hash, subject))
	}
	paragraphs := []string{
		fmt.Sprintf(flow.c.Tr.CombineReviewQuestion, len(lines)),
		strings.Join(lines, "\n"),
		flow.c.Tr.CombineTodosReplaces,
	}
	if refs := plan.UpdateRefs(); len(refs) > 0 {
		names := make([]string, len(refs))
		for i, ref := range refs {
			names[i] = promptmark.Branch(strings.TrimPrefix(ref, "refs/heads/"))
		}
		paragraphs = append(paragraphs, fmt.Sprintf(flow.c.Tr.CombineTodosBranches, strings.Join(names, ", ")))
	}
	prompt := strings.Join(paragraphs, "\n\n")
	flow.c.Confirm(types.ConfirmOpts{
		Title:       flow.c.Tr.CombineReviewTitle,
		Prompt:      prompt,
		HandleClose: flow.checkRepository,
		HandleConfirm: func() error {
			if err := flow.checkRepository(); err != nil {
				return err
			}
			message := flow.draft
			if message == "" {
				message = plan.Summary() + "\n\n" + plan.Description()
			}
			return flow.openMessageEditor(message, plan)
		},
	})
	return nil
}

func (flow *forkCombineTodosFlow) openMessageEditor(message string, plan git_commands.CombineTodosPlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	flow.draft = message
	flow.c.Helpers().Commits.OpenCommitMessagePanel(&helpers.OpenCommitMessagePanelOpts{
		SummaryTitle:     flow.c.Tr.CombineKeeperTitle,
		DescriptionTitle: flow.c.Tr.CombineDescriptionTitle,
		InitialMessage:   message,
		OnConfirm: func(summary, description string) error {
			return flow.apply(plan, combineMessage(summary, description))
		},
	})
	return nil
}

// apply writes the combine once. The todo list is checked again on the worker, just before the
// write; a change since the review refuses the combine, and nothing is written.
func (flow *forkCombineTodosFlow) apply(plan git_commands.CombineTodosPlan, message string) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	if flow.started {
		return utils.BugError("the combine command has already started")
	}
	flow.started = true
	flow.draft = message
	progress := fmt.Sprintf(flow.c.Tr.CombineApplying, len(plan.Hashes()))
	return flow.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: progress}, func(gocui.Task) error {
		if err := flow.checkRepository(); err != nil {
			flow.c.OnUIThread(func() error { flow.started = false; return err })
			return nil
		}
		newOID, err := flow.git.Rebase.ApplyCombineTodos(plan, message)
		if err != nil {
			flow.c.OnUIThread(func() error {
				flow.started = false
				return flow.failApply(plan, message, err)
			})
			return nil
		}
		flow.c.OnUIThread(func() error {
			flow.started = false
			return flow.selectCombined(newOID)
		})
		return nil
	})
}

// failApply reports a failed write. A changed todo list or rebase stop refreshes the Commits
// view and stops, as HistoryTargetChanged says. Any other failure keeps the message for another try.
func (flow *forkCombineTodosFlow) failApply(plan git_commands.CombineTodosPlan, message string, err error) error {
	if errors.Is(err, git_commands.ErrCombineTodosChanged) || errors.Is(err, git_commands.ErrCombineStoppedOnConflict) {
		flow.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.REBASE_COMMITS}})
		flow.c.Alert(flow.c.Tr.CombineErrorTitle, flow.c.Tr.HistoryTargetChanged)
		return nil
	}
	if rErr := flow.checkRepository(); rErr != nil {
		return errors.Join(err, rErr)
	}
	if oErr := flow.openMessageEditor(message, plan); oErr != nil {
		return errors.Join(err, oErr)
	}
	flow.c.Alert(flow.c.Tr.CombineErrorTitle, err.Error())
	return nil
}

// selectCombined refreshes the todo list and puts the cursor on the combined row. The commit
// selection is cleared: the combine has used it.
func (flow *forkCombineTodosFlow) selectCombined(newOID string) error {
	flow.c.Contexts().LocalCommits.ClearMultiSelection()
	flow.c.Refresh(types.RefreshOptions{
		Scope:           []types.RefreshableView{types.REBASE_COMMITS},
		CommitSelection: types.KeepCommitSelectionByHash,
		Then: func() error {
			flow.c.Contexts().LocalCommits.SelectCommitByHash(newOID)
			return nil
		},
	})
	return nil
}

// translateError gives a refusal from the backend in the GUI's words; other errors are returned as they are.
func (flow *forkCombineTodosFlow) translateError(err error) error {
	if errors.Is(err, git_commands.ErrCombineStoppedOnConflict) {
		return errors.New(flow.c.Tr.CombineTodosStopped)
	}
	var notPending *utils.ErrCombineNotPending
	if errors.As(err, &notPending) {
		shortOIDs := make([]string, len(notPending.Hashes))
		for i, hash := range notPending.Hashes {
			shortOIDs[i] = utils.ShortHash(hash)
		}
		text := flow.c.Tr.CombineTodosNotPending
		if len(notPending.Hashes) == 1 {
			text = flow.c.Tr.CombineTodosNotPendingOne
		}
		return fmt.Errorf(text, strings.Join(shortOIDs, ", "))
	}
	var refused *utils.ErrCombineRefused
	if !errors.As(err, &refused) {
		return err
	}
	switch refused.Reason {
	case utils.CombineRefusedAction:
		return fmt.Errorf(flow.c.Tr.CombineTodosActionRefused, utils.ShortHash(refused.Hash), refused.Command.String(),
			flow.c.CommandKeyLabel("commit.mark-pick", "commits"))
	case utils.CombineRefusedMerge:
		return fmt.Errorf(flow.c.Tr.CombineTodosMergeRefused, utils.ShortHash(refused.Hash))
	case utils.CombineRefusedBetween:
		return fmt.Errorf(flow.c.Tr.CombineTodosBetweenRefused, refused.Command.String())
	case utils.CombineRefusedNotCommit:
		return errors.New(flow.c.Tr.CombineTodosNotCommit)
	case utils.CombineRefusedFixed:
		return fmt.Errorf(flow.c.Tr.CombineTodosFixedRefused, utils.ShortHash(refused.Hash))
	}
	return err
}

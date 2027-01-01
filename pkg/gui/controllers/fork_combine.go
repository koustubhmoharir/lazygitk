package controllers

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

func (self *BasicCommitsController) combineSelectedBinding() *types.Binding {
	return &types.Binding{
		CommandID: "commit.combine-selected", Verb: "combine", Description: self.c.Tr.CombineSelected,
		Handler:   self.beginCombineSelected,
		OpensMenu: true,
		GetDisabledReason: func() *types.DisabledReason {
			// Fork: in a paused rebase one commit may be selected, when it is a block's
			// head or fixup; beginCombineTodos decides; see fork_combine_todos.go.
			if self.c.Model().WorkingTreeStateAtLastCommitRefresh.Rebasing {
				if len(forkSelectionHashes(self.context)) == 0 {
					return &types.DisabledReason{Text: self.c.Tr.CombineSelectCommits, Inapplicable: true}
				}
				return nil
			}
			if _, ok := forkCombineSelection(self.context); !ok {
				return &types.DisabledReason{Text: self.c.Tr.CombineSelectCommits, Inapplicable: true}
			}
			return nil
		},
	}
}

func forkCombineSelection(context ContainsCommits) ([]string, bool) {
	hashes := forkSelectionHashes(context)
	if len(hashes) < 2 {
		return nil, false
	}
	for _, hash := range hashes {
		if !isFullSelectedCommitOID(hash) {
			return nil, false
		}
	}
	return hashes, true
}

func (self *BasicCommitsController) beginCombineSelected() error {
	// Fork: in a paused rebase the combine edits the todo list; see fork_combine_todos.go.
	if self.c.Model().WorkingTreeStateAtLastCommitRefresh.Rebasing {
		return beginCombineTodos(self.c, forkSelectionHashes(self.context))
	}
	oids, ok := forkCombineSelection(self.context)
	if !ok {
		return errors.New(self.c.Tr.CombineSelectCommits)
	}
	flow := &forkCombineFlow{c: self.c, git: self.c.Git(), generation: self.c.State().GetRepoGeneration(), oids: slices.Clone(oids)}
	return flow.prepare(false)
}

type forkCombineFlow struct {
	c              *ControllerCommon
	git            *commands.GitCommand
	generation     int
	oids           []string
	draft          string
	editorPlan     *git_commands.CapturedCombinePlan
	started        bool
	reviewAccepted bool
}

func (flow *forkCombineFlow) acceptReviewOnce() bool {
	if flow.reviewAccepted {
		return false
	}
	flow.reviewAccepted = true
	return true
}

func (flow *forkCombineFlow) claimMutationOnce() bool {
	if flow.started {
		return false
	}
	flow.started = true
	return true
}

func (flow *forkCombineFlow) checkRepository() error {
	if flow.c.Git() != flow.git || flow.c.State().GetRepoGeneration() != flow.generation {
		return errors.New(flow.c.Tr.CombineRepositoryChanged)
	}
	return nil
}

func (flow *forkCombineFlow) prepare(changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	draft, editorPlan := flow.draft, flow.editorPlan
	return flow.c.WithWaitingStatus(flow.c.Tr.CombineChecking, func(gocui.Task) error {
		plan, err := flow.git.Rebase.PrepareCombinePlan(slices.Clone(flow.oids))
		if err != nil {
			err = flow.planError(err)
			if editorPlan != nil {
				flow.c.OnUIThread(func() error { return flow.recoverDraft(*editorPlan, draft, err) })
				return nil
			}
			return err
		}
		// The rebase that the combine makes is counted here, on the worker, as the review shows it.
		rewritten, err := flow.git.Branch.CountRewrittenCommits(slices.Clone(flow.oids))
		if err != nil {
			if editorPlan != nil {
				flow.c.OnUIThread(func() error { return flow.recoverDraft(*editorPlan, draft, err) })
				return nil
			}
			return err
		}
		flow.c.OnUIThread(func() error { return flow.review(plan, rewritten, changed) })
		return nil
	})
}

func (flow *forkCombineFlow) review(plan git_commands.CapturedCombinePlan, rewritten git_commands.RewrittenCommits, changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	paths := plan.IgnoredFiles()
	if len(paths) > 0 {
		flow.c.Confirm(types.ConfirmOpts{
			Title:         flow.c.Tr.SelectedRebaseIgnoredTitle,
			Prompt:        flow.c.Tr.CombineIgnoredPrompt + "\n\n- " + strings.Join(markedPaths(paths), "\n- "),
			HandleClose:   flow.checkRepository,
			HandleConfirm: func() error { return flow.reviewApproved(plan.WithIgnoredFilesApproved(), rewritten, changed) },
		})
		return nil
	}
	return flow.reviewApproved(plan, rewritten, changed)
}

func (flow *forkCombineFlow) reviewApproved(plan git_commands.CapturedCombinePlan, rewritten git_commands.RewrittenCommits, changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	topology := plan.Topology()
	selected := topology.SelectedCommits()
	lines := make([]string, 0, len(selected))
	for i, commit := range selected {
		subject, _, _ := strings.Cut(commit.Message, "\n")
		lines = append(lines, reviewedCommitLine(i, len(selected), commit.OID, subject))
	}
	paragraphs := []string{}
	if changed {
		paragraphs = append(paragraphs, flow.c.Tr.ReviewChangedNote)
	}
	paragraphs = append(paragraphs, fmt.Sprintf(flow.c.Tr.CombineReviewQuestion, len(selected)), strings.Join(lines, "\n"), combineRewrittenParagraph(flow.c.Tr, rewritten))
	prompt := strings.Join(paragraphs, "\n\n")
	flow.c.Confirm(types.ConfirmOpts{Title: flow.c.Tr.CombineReviewTitle, Prompt: prompt, HandleClose: flow.checkRepository, HandleConfirm: func() error {
		if err := flow.checkRepository(); err != nil {
			return err
		}
		if !flow.acceptReviewOnce() {
			return utils.BugError("the combine review has already been accepted")
		}
		message := flow.draft
		if message == "" {
			message = topology.Summary() + "\n\n" + topology.Description()
		}
		return flow.openMessageEditor(message, plan)
	}})
	return nil
}

// combineRewrittenParagraph says what the combine does to the commits after the selected ones:
// the combined commit takes the place of the oldest, and the others are rebased. It names the
// published commits that the rebase rewrites.
func combineRewrittenParagraph(tr *i18n.TranslationSet, rewritten git_commands.RewrittenCommits) string {
	parts := []string{tr.CombineReplaces}
	switch {
	case rewritten.Others == 1:
		parts = append(parts, fmt.Sprintf(tr.CombineRebasedOne, rewritten.Others))
	case rewritten.Others > 1:
		parts = append(parts, fmt.Sprintf(tr.CombineRebasedMany, rewritten.Others))
	}
	if pushed := helpers.RebasePushedLine(tr, rewritten.Pushed()); pushed != "" {
		parts = append(parts, pushed)
	}
	return strings.Join(parts, " ")
}

func combineMessage(summary, description string) string {
	if description == "" {
		return summary
	}
	return summary + "\n\n" + description
}

func (flow *forkCombineFlow) stale(plan git_commands.CapturedCombinePlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	return flow.c.Menu(types.CreateMenuOptions{Title: flow.c.Tr.CombineReviewTitle, Prompt: flow.c.Tr.CombineStalePrompt, Items: []*types.MenuItem{
		{CommandID: "commit.combine-selected.review-fresh", Verb: "review", Label: flow.c.Tr.CombineFreshReview, OnPress: func() error { return flow.prepare(true) }},
		{CommandID: "commit.combine-selected.edit-draft", Verb: "edit", Label: flow.c.Tr.CombineEditMessage, OnPress: func() error { return flow.openMessageEditor(flow.draft, plan) }},
		{CommandID: "commit.combine-selected.cancel-stale", Verb: "cancel", Label: flow.c.Tr.Cancel, OnPress: flow.checkRepository},
	}})
}

func (flow *forkCombineFlow) openMessageEditor(message string, plan git_commands.CapturedCombinePlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	flow.draft = message
	flow.editorPlan = &plan
	flow.c.Helpers().Commits.OpenCommitMessagePanel(&helpers.OpenCommitMessagePanelOpts{SummaryTitle: flow.c.Tr.CombineKeeperTitle, DescriptionTitle: flow.c.Tr.CombineDescriptionTitle, InitialMessage: message, OnConfirm: func(summary, description string) error { return flow.apply(plan, combineMessage(summary, description)) }})
	return nil
}

func (flow *forkCombineFlow) recoverDraft(plan git_commands.CapturedCombinePlan, message string, cause error) error {
	if err := flow.checkRepository(); err != nil {
		return errors.Join(cause, err)
	}
	if err := flow.openMessageEditor(message, plan); err != nil {
		return errors.Join(cause, err)
	}
	flow.c.Alert(flow.c.Tr.CombineErrorTitle, cause.Error())
	return nil
}

func (flow *forkCombineFlow) apply(plan git_commands.CapturedCombinePlan, message string) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	if !flow.claimMutationOnce() {
		return utils.BugError("the combine command has already started")
	}
	flow.draft = message
	signing := flow.git.Config.NeedsGpgSubprocessForCommit()
	progress := fmt.Sprintf(flow.c.Tr.CombineApplying, len(plan.Topology().SelectedOIDs()))
	return flow.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: progress}, func(gocui.Task) error {
		if err := flow.checkRepository(); err != nil {
			flow.c.RefreshFromWorker(selectedRebaseRefreshOptions(false))
			flow.c.OnUIThread(func() error {
				flow.started = false
				return flow.checkRepository()
			})
			return nil
		}
		cmd, cleanup, err := flow.git.Rebase.CombineCommand(plan, message)
		if err != nil {
			if errors.Is(err, git_commands.ErrBranchActionChanged) || errors.Is(err, git_commands.ErrRebaseIgnoredApprovalRequired) {
				flow.c.RefreshFromWorker(selectedRebaseRefreshOptions(false))
				flow.c.OnUIThread(func() error { flow.started = false; flow.reviewAccepted = false; return flow.stale(plan) })
				return nil
			}
			flow.c.RefreshFromWorker(selectedRebaseRefreshOptions(false))
			flow.c.OnUIThread(func() error {
				flow.started = false
				return flow.recoverDraft(plan, message, flow.planError(err))
			})
			return nil
		}
		if signing {
			flow.c.OnUIThread(func() error { return flow.runTerminal(cmd, cleanup) })
			return nil
		}
		defer cleanup()
		result := cmd.Run()
		return flow.c.Helpers().MergeAndRebase.CheckMergeOrRebaseWithRefreshOptions(result, selectedRebaseRefreshOptions(result == nil))
	})
}

// planError translates the refusals of the backend into the GUI's words. Other errors are
// returned as they are.
func (flow *forkCombineFlow) planError(err error) error {
	var notInHead *git_commands.CommitsNotInHeadError
	if errors.As(err, &notInHead) {
		return commitsNotInHeadError(flow.c.Tr, notInHead.OIDs)
	}
	var refused *git_commands.CombineHistoryRefusedError
	if !errors.As(err, &refused) {
		return err
	}
	tr := flow.c.Tr
	switch refused.Reason {
	case git_commands.CombineHistoryMergeInWay:
		return fmt.Errorf(tr.CombineMergeInWay, utils.ShortHash(refused.OID))
	case git_commands.CombineHistoryMergeSelected:
		return fmt.Errorf(tr.CombineMergeSelected, utils.ShortHash(refused.OID))
	case git_commands.CombineHistoryNotOneLine:
		return errors.New(tr.CombineNotOneLine)
	case git_commands.CombineHistoryShallow:
		return fmt.Errorf(tr.CombineShallow, utils.ShortHash(refused.OID))
	case git_commands.CombineHistoryEmptyMessage:
		return errors.New(tr.CombineNeedsMessage)
	}
	return err
}

func (flow *forkCombineFlow) runTerminal(cmd *oscommands.CmdObj, cleanup func()) error {
	defer cleanup()
	if err := flow.checkRepository(); err != nil {
		return err
	}
	_, result := flow.c.RunSubprocess(flow.git.Rebase.ReturnToAppOnConflict(cmd))
	return flow.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: flow.c.Tr.CombineApplying}, func(gocui.Task) error {
		return flow.c.Helpers().MergeAndRebase.CheckRebaseSubprocessResult(result, selectedRebaseRefreshOptions(result == nil))
	})
}

package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands"
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

func (self *BasicCommitsController) selectedCommitRebaseBinding(opts types.KeybindingsOpts) *types.Binding {
	return &types.Binding{
		CommandID: "branch.rebase-current-onto-selected-commit", Verb: "rebase",
		Keys:    opts.GetKeys(opts.Config.Commits.RebaseOntoSelectedCommit),
		Handler: self.beginSelectedCommitRebase,
		GetDisabledReason: func() *types.DisabledReason {
			_, reason := self.selectedRebaseSource()
			return reason
		},
		Description: self.c.Tr.RebaseOntoSelectedCommit,
		Tooltip:     self.c.Tr.SelectedRebaseTooltip, OpensMenu: true,
	}
}

func (self *BasicCommitsController) selectedRebaseSource() (*models.Commit, *types.DisabledReason) {
	selected, _, _ := self.context.GetSelectedItems()
	if len(selected) > 1 {
		return nil, &types.DisabledReason{Text: self.c.Tr.SelectedRebaseSeveralCommits}
	}
	if len(selected) != 1 || selected[0] == nil || !isFullSelectedCommitOID(selected[0].Hash()) {
		return nil, &types.DisabledReason{Text: self.c.Tr.SelectedRebaseSelectCommit}
	}
	return selected[0], nil
}

func (self *BasicCommitsController) beginSelectedCommitRebase() error {
	commit, reason := self.selectedRebaseSource()
	if reason != nil {
		return disabledReasonError(reason)
	}
	oid := commit.Hash()
	for _, branch := range self.c.Model().Branches {
		if self.context == self.c.Contexts().LocalCommits && branch.Head && !branch.DetachedHead && branch.CommitHash == oid {
			return helpers.RebaseCurrentOntoCapturedRefAt(self.c.HelperCommon, branch.FullRefName(), oid)
		}
	}
	ref, _, err := self.c.Git().Branch.CurrentHead()
	if err != nil {
		return err
	}
	if ref == "" {
		return errors.New("Can't rebase: no branch is checked out.")
	}
	head := strings.TrimPrefix(ref, "refs/heads/")
	flow := &selectedCommitRebaseFlow{
		c: self.c, git: self.c.Git(), oid: oid, head: head,
		target: presentation.CommitLabel(oid, commit.Name),
	}
	return self.c.Menu(types.CreateMenuOptions{
		Title: promptmark.Strip(fmt.Sprintf(self.c.Tr.SelectedRebaseMenuTitle, head, flow.target)),
		Items: []*types.MenuItem{
			{
				CommandID: "branch.rebase-current-onto-selected-commit.ordinary", Verb: "rebase",
				Label: self.c.Tr.SelectedRebaseOrdinary, Keys: menuKey('r'), OpensMenu: true,
				OnPress: func() error { return flow.prepare(false) },
			},
			{
				CommandID: "branch.rebase-current-onto-selected-commit.preserve-merges", Verb: "rebase",
				Label: self.c.Tr.SelectedRebasePreserveMerges, Keys: menuKey('m'), OpensMenu: true,
				OnPress: func() error { return flow.prepare(true) },
			},
		},
	})
}

// Keep source and repository captured across topology, history and risk modals.
// Never read a later commit selection or the marked-base mode in this flow.
type selectedCommitRebaseFlow struct {
	c      *ControllerCommon
	git    *commands.GitCommand
	oid    string
	head   string
	target string
}

func (flow *selectedCommitRebaseFlow) checkRepository() error {
	if flow.c.Git() != flow.git {
		return errors.New(flow.c.Tr.SelectedRebaseRepositoryChanged)
	}
	return nil
}

func (flow *selectedCommitRebaseFlow) prepare(preserveMerges bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	return flow.c.WithWaitingStatus(fmt.Sprintf(flow.c.Tr.BranchActionCheckingStatus, flow.head), func(gocui.Task) error {
		plan, err := flow.git.Rebase.PrepareSelectedCommitRebase(flow.oid, preserveMerges)
		if err != nil {
			return helpers.RebaseRefusal(flow.c.HelperCommon, err)
		}
		flow.c.OnUIThread(func() error { return flow.present(plan, false) })
		return nil
	})
}

func (flow *selectedCommitRebaseFlow) present(plan git_commands.SelectedCommitRebasePlan, changed bool) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	prompt := helpers.SelectedRebasePrompt(flow.c.Tr, flow.head, flow.target, plan)
	if changed {
		prompt = fmt.Sprintf(flow.c.Tr.SelectedRebaseChangedNote, flow.head) + "\n\n" + prompt
	}
	flow.c.Confirm(types.ConfirmOpts{
		Title: flow.c.Tr.RebaseBranch, Prompt: prompt,
		HandleConfirm: func() error { return flow.reviewIgnoredFiles(plan) },
	})
	return nil
}

func (flow *selectedCommitRebaseFlow) reviewIgnoredFiles(plan git_commands.SelectedCommitRebasePlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	paths := plan.IgnoredFiles()
	if len(paths) == 0 {
		return flow.apply(plan)
	}
	// The approval leads so the reviewed action is selected; Cancel follows it.
	items := []*types.MenuItem{
		{
			CommandID: "branch.rebase-current-onto-selected-commit.approve-ignored-overwrite", Verb: "rebase",
			Label: flow.c.Tr.SelectedRebaseApproveIgnored, Keys: menuKey('p'),
			OnPress: func() error { return flow.apply(plan.WithIgnoredFilesApproved()) },
		},
		{
			CommandID: "branch.rebase-current-onto-selected-commit.cancel-risk", Verb: "cancel",
			Label: flow.c.Tr.Cancel, OnPress: func() error { return nil },
		},
	}
	// File rows, rather than an unbounded prompt header, keep the full risk
	// list scrollable. Enter on a file only reopens review, never approves it.
	for _, path := range paths {
		quoted := fmt.Sprintf("%q", path)
		items = append(items, &types.MenuItem{
			CommandID: "branch.rebase-current-onto-selected-commit.inspect-ignored-path", Verb: "inspect",
			Label: quoted, Tooltip: quoted, OpensMenu: true,
			OnPress: func() error { return flow.reviewIgnoredFiles(plan) },
		})
	}
	return flow.c.Menu(types.CreateMenuOptions{
		Title:      flow.c.Tr.SelectedRebaseIgnoredTitle,
		Prompt:     flow.c.Tr.SelectedRebaseIgnoredPrompt,
		HideCancel: true, Items: items,
	})
}

func (flow *selectedCommitRebaseFlow) apply(plan git_commands.SelectedCommitRebasePlan) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	generation := flow.c.State().GetRepoGeneration()
	signing := flow.git.Config.NeedsGpgSubprocessForCommit()
	helper := flow.c.Helpers().MergeAndRebase
	return flow.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: flow.c.Tr.SelectedRebaseApplying}, func(task gocui.Task) error {
		cmd, err := flow.git.Rebase.SelectedCommitRebaseCommand(plan)
		if errors.Is(err, git_commands.ErrSelectedCommitRebaseChanged) {
			fresh, prepareErr := flow.git.Rebase.PrepareSelectedCommitRebase(flow.oid, plan.PreserveMerges())
			if prepareErr != nil {
				flow.c.RefreshFromWorker(selectedRebaseRefreshOptions(false))
				return prepareErr
			}
			// Queue fresh review before buffered input can replay against old state.
			flow.c.OnUIThread(func() error { return flow.present(fresh, true) })
			return nil
		}
		if err != nil {
			flow.c.RefreshFromWorker(selectedRebaseRefreshOptions(false))
			return err
		}
		follow := helpers.CaptureSubmodules(flow.c.HelperCommon, flow.git, generation)
		if signing {
			flow.c.OnUIThread(func() error { return flow.runTerminal(cmd, follow) })
			return nil
		}
		result := cmd.Run()
		follow.Follow(task, result)
		err = helper.CheckMergeOrRebaseWithRefreshOptions(result, selectedRebaseRefreshOptions(result == nil))
		follow.Report()
		return err
	})
}

func (flow *selectedCommitRebaseFlow) runTerminal(cmd *oscommands.CmdObj, follow *helpers.SubmoduleFollow) error {
	if err := flow.checkRepository(); err != nil {
		return err
	}
	_, result := flow.c.RunSubprocess(flow.git.Rebase.ReturnToAppOnConflict(cmd))
	helper := flow.c.Helpers().MergeAndRebase
	return flow.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: flow.c.Tr.SelectedRebaseApplying}, func(task gocui.Task) error {
		follow.Follow(task, result)
		err := helper.CheckRebaseSubprocessResult(result, selectedRebaseRefreshOptions(result == nil))
		follow.Report()
		return err
	})
}

func selectedRebaseRefreshOptions(success bool) types.RefreshOptions {
	selection := types.KeepCommitSelectionByHash
	if success {
		selection = types.SelectHeadCommit
	}
	return types.RefreshOptions{
		Scope:          []types.RefreshableView{types.BRANCHES, types.COMMITS, types.SUB_COMMITS, types.FILES, types.REFLOG, types.WORKTREES, types.BISECT_INFO},
		BatchUIUpdates: true, CommitSelection: selection,
		BranchSelection: types.KeepBranchSelectionByName,
	}
}

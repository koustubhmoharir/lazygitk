package controllers

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

type RemoteBranchesController struct {
	baseController
	*ListControllerTrait[*models.RemoteBranch]
	c *ControllerCommon
}

var _ types.IController = &RemoteBranchesController{}

func NewRemoteBranchesController(
	c *ControllerCommon,
) *RemoteBranchesController {
	return &RemoteBranchesController{
		baseController: baseController{},
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().RemoteBranches,
			c.Contexts().RemoteBranches.GetSelected,
			c.Contexts().RemoteBranches.GetSelectedItems,
		),
		c: c,
	}
}

func (self *RemoteBranchesController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	// Fork: the ref list's selection (Space, t c, w a and w d) is added by refListBindings
	// (fork_ref_multi_select.go).
	return refListBindings[*models.RemoteBranch](self.c, self.c.Contexts().RemoteBranches, []*types.Binding{
		// Fork: add keyless ref-only placement from the captured selected remote.
		self.branchPlacementBinding(),
		// Fork: w b shows the remote branch with its history (see fork_ref_scope_filter.go).
		self.refScopeFilterBinding(),
		// Fork: w v shows the remote branch's commit in Commits (see fork_show_in_commits.go).
		self.showInCommitsBinding(),
		{
			CommandID:         "remote-branch.checkout",
			Verb:              "checkout",
			Keys:              opts.GetKeys(opts.Config.Universal.Select),
			Handler:           self.withItem(self.checkoutBranch),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.Checkout,
			Tooltip:           self.c.Tr.RemoteBranchCheckoutTooltip,
			DisplayOnScreen:   true,
		},
		{
			CommandID:         "branch.create-and-checkout",
			Verb:              "create",
			Keys:              opts.GetKeys(opts.Config.Universal.New),
			Handler:           self.withItem(self.newLocalBranch),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.NewBranch,
		},
		{
			CommandID:   "worktree.create-menu",
			Verb:        "create-worktree",
			Keys:        opts.GetKeys(opts.Config.Universal.NewWorktree),
			Handler:     self.withItem(self.c.Helpers().Worktree.NewWorktreeMenuForRemoteBranch),
			Description: self.c.Tr.NewWorktree,
			OpensMenu:   true,
		},
		// Fork: merge and rebase act on the captured ref, not on the rows, so they run with a log filter on.
		{
			CommandID:         "branch.merge-selected-into-current",
			Verb:              "merge",
			Keys:              opts.GetKeys(opts.Config.Branches.MergeIntoCurrentBranch),
			Handler:           self.withItem(self.merge),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.Merge,
			Tooltip:           self.c.Tr.MergeBranchTooltip,
			DisplayOnScreen:   true,
		},
		{
			CommandID:         "branch.rebase-current-onto-selected",
			Verb:              "rebase",
			Keys:              opts.GetKeys(opts.Config.Branches.RebaseBranch),
			Handler:           self.withItem(self.rebase),
			GetDisabledReason: self.require(self.singleItemSelected()),
			// Fork: name the current destination and selected source explicitly.
			Description:     self.c.Tr.BranchSyncRebaseCurrentOntoSelected,
			Tooltip:         self.c.Tr.RebaseBranchTooltip,
			OpensMenu:       true,
			DisplayOnScreen: true,
		},
		{
			// Fork: g p prunes the remote whose branches are listed (fork_remote_prune.go).
			CommandID:   "remote-branch.prune",
			Verb:        "prune",
			Handler:     self.prune,
			Description: self.c.Tr.ForkPruneRemote,
			Tooltip:     self.c.Tr.ForkPruneTooltip,
		},
		{
			CommandID:         "remote-branch.delete",
			Verb:              "delete",
			Keys:              opts.GetKeys(opts.Config.Universal.Remove),
			Handler:           self.withItems(self.delete),
			GetDisabledReason: self.require(self.itemRangeSelected()),
			Description:       self.c.Tr.Delete,
			Tooltip:           self.c.Tr.DeleteRemoteBranchTooltip,
			DisplayOnScreen:   true,
		},
		{
			CommandID:         "branch.set-upstream-to-selection",
			Verb:              "set-upstream",
			Keys:              opts.GetKeys(opts.Config.Branches.SetUpstream),
			Handler:           self.withItem(self.setAsUpstream),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.SetAsUpstream,
			Tooltip:           self.c.Tr.SetAsUpstreamTooltip,
			DisplayOnScreen:   true,
		},
		{
			CommandID:   "remote-branch.sort-menu",
			Verb:        "sort",
			Keys:        opts.GetKeys(opts.Config.Branches.SortOrder),
			Handler:     self.createSortMenu,
			Description: self.c.Tr.SortOrder,
			OpensMenu:   true,
		},
		{
			CommandID:         "branch.reset-menu",
			Verb:              "reset",
			Keys:              opts.GetKeys(opts.Config.Commits.ViewResetOptions),
			Handler:           self.withItem(self.createResetMenu),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.ViewResetOptions,
			Tooltip:           self.c.Tr.ResetTooltip,
			OpensMenu:         true,
		},
		{
			CommandID: "diff.ref.external",
			Verb:      "external-diff-context",
			Keys:      opts.GetKeys(opts.Config.Universal.OpenDiffTool),
			Handler: self.withItem(func(selectedBranch *models.RemoteBranch) error {
				return self.c.Helpers().Diff.OpenDiffToolForRef(selectedBranch)
			}),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.OpenDiffTool,
		},
	})
}

func (self *RemoteBranchesController) GetOnRenderToMain() func() {
	return func() {
		var task types.UpdateTask
		remoteBranch := self.context().GetSelected()
		if remoteBranch == nil {
			task = types.NewRenderStringTask("No branches for this remote")
		} else {
			cmdObj := self.c.Git().Branch.GetGraphCmdObj(remoteBranch.FullRefName())
			task = types.NewRunCommandTask(cmdObj.GetCmd())
		}

		self.c.RenderToMainViews(types.RefreshMainOpts{
			Pair: self.c.MainViewPairs().Normal,
			Main: &types.ViewUpdateOpts{
				Title: "Remote Branch",
				Task:  task,
			},
		})
	}
}

func (self *RemoteBranchesController) context() *context.RemoteBranchesContext {
	return self.c.Contexts().RemoteBranches
}

// Fork: prune (g p) acts on the remote whose branches are listed, whatever is selected.
func (self *RemoteBranchesController) prune() error {
	remote := self.c.Contexts().RemoteBranches.RemoteName()
	if remote == "" {
		return nil
	}
	return forkPruneRemote(self.c, remote)
}

func (self *RemoteBranchesController) delete(selectedBranches []*models.RemoteBranch) error {
	// Fork: preserve selected cache refs and named remotes across native
	// destination discovery, explicit deletion review and completion.
	sources := make([]helpers.RemoteBranchDeleteSource, len(selectedBranches))
	for i, branch := range selectedBranches {
		sources[i] = helpers.RemoteBranchDeleteSource{Ref: branch.FullRefName(), Remote: branch.RemoteName}
	}
	return helpers.DeleteSelectedRemoteBranches(self.c.HelperCommon, sources)
}

func (self *RemoteBranchesController) merge(selectedBranch *models.RemoteBranch) error {
	// Fork: preserve the exact selected source namespace through merge review.
	return self.c.Helpers().MergeAndRebase.MergeRefIntoCheckedOutBranch(selectedBranch.FullRefName())
}

func (self *RemoteBranchesController) rebase(selectedBranch *models.RemoteBranch) error {
	// Fork: retain the exact selected remote ref through captured rebase review.
	return self.c.Helpers().MergeAndRebase.RebaseOntoRef(selectedBranch.FullRefName())
}

func (self *RemoteBranchesController) createSortMenu() error {
	return self.c.Helpers().Refs.CreateSortOrderMenu(
		[]string{"alphabetical", "date"},
		self.c.Tr.SortOrderPromptRemoteBranches,
		func(sortOrder string) error {
			if self.c.UserConfig().Git.RemoteBranchSortOrder != sortOrder {
				self.c.UserConfig().Git.RemoteBranchSortOrder = sortOrder
				self.c.Contexts().RemoteBranches.SetSelection(0)
				self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.REMOTES}})
			}
			return nil
		},
		self.c.UserConfig().Git.RemoteBranchSortOrder)
}

func (self *RemoteBranchesController) createResetMenu(selectedBranch *models.RemoteBranch) error {
	return self.c.Helpers().Refs.CreateGitResetMenu(selectedBranch.FullName(), selectedBranch.FullRefName())
}

func (self *RemoteBranchesController) setAsUpstream(selectedBranch *models.RemoteBranch) error {
	checkedOutBranch := self.c.Helpers().Refs.GetCheckedOutRef()

	message := utils.ResolvePlaceholderString(
		self.c.Tr.SetUpstreamMessage,
		map[string]string{
			"checkedOut": checkedOutBranch.Name,
			"selected":   selectedBranch.FullName(),
		},
	)

	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.SetUpstreamTitle,
		Prompt: message,
		HandleConfirm: func() error {
			self.c.LogAction(self.c.Tr.Actions.SetBranchUpstream)
			if err := self.c.Git().Branch.SetUpstream(selectedBranch.RemoteName, selectedBranch.Name, checkedOutBranch.Name); err != nil {
				return err
			}

			self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.BRANCHES, types.REMOTES}})
			return nil
		},
	})

	return nil
}

func (self *RemoteBranchesController) newLocalBranch(selectedBranch *models.RemoteBranch) error {
	// will set to the remote's branch name without the remote name
	nameSuggestion := strings.SplitAfterN(selectedBranch.RefName(), "/", 2)[1]

	return self.c.Helpers().Refs.NewBranch(selectedBranch.FullRefName(), selectedBranch.RefName(), nameSuggestion)
}

func (self *RemoteBranchesController) checkoutBranch(selectedBranch *models.RemoteBranch) error {
	return self.c.Helpers().Refs.CheckoutRemoteBranch(selectedBranch.FullName(), selectedBranch.Name)
}

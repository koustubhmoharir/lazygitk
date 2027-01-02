package controllers

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/i18n"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/samber/lo"
)

type BranchesController struct {
	baseController
	*ListControllerTrait[*models.Branch]
	c *ControllerCommon
}

var _ types.IController = &BranchesController{}

func NewBranchesController(
	c *ControllerCommon,
) *BranchesController {
	return &BranchesController{
		baseController: baseController{},
		c:              c,
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().Branches,
			c.Contexts().Branches.GetSelected,
			c.Contexts().Branches.GetSelectedItems,
		),
	}
}

func (self *BranchesController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	// Fork: expose preselected reset modes alongside the upstream bindings. The ref list's
	// selection (Space, t c, w a and w d) is added by refListBindings (fork_ref_multi_select.go).
	return refListBindings[*models.Branch](self.c, self.context(), self.addSelectedResetBindings([]*types.Binding{
		// Fork: add keyless ref-only placement from the captured selected branch.
		self.branchPlacementBinding(),
		// Fork: w b shows the branch with its upstream (see fork_branch_scope_filter.go).
		self.branchScopeFilterBinding(),
		// Fork: w v shows the branch's commit in Commits (see fork_show_in_commits.go).
		self.showInCommitsBinding(),
		{
			CommandID: "branch.checkout",
			Verb:      "checkout",
			Keys:      opts.GetKeys(opts.Config.Universal.Select),
			Handler:   self.withItem(self.press),
			GetDisabledReason: self.require(
				self.singleItemSelected(),
				self.notPulling,
			),
			Description:     self.c.Tr.Checkout,
			Tooltip:         self.c.Tr.CheckoutTooltip,
			DisplayOnScreen: true,
		},
		{
			CommandID:         "branch.create-and-checkout",
			Verb:              "create",
			Keys:              opts.GetKeys(opts.Config.Universal.New),
			Handler:           self.withItem(self.newBranch),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.NewBranch,
			DisplayOnScreen:   true,
		},
		{
			CommandID:         "branch.move-commits-to-new",
			Verb:              "move-commits",
			Keys:              opts.GetKeys(opts.Config.Branches.MoveCommitsToNewBranch),
			Handler:           self.c.Helpers().Refs.MoveCommitsToNewBranch,
			GetDisabledReason: self.c.Helpers().Refs.CanMoveCommitsToNewBranch,
			Description:       self.c.Tr.MoveCommitsToNewBranch,
			Tooltip:           self.c.Tr.MoveCommitsToNewBranchTooltip,
		},
		{
			CommandID:   "worktree.create-menu",
			Verb:        "create-worktree",
			Keys:        opts.GetKeys(opts.Config.Universal.NewWorktree),
			Handler:     self.withItem(self.c.Helpers().Worktree.NewWorktreeMenuForBranch),
			Description: self.c.Tr.NewWorktree,
			OpensMenu:   true,
		},
		{
			CommandID:         "branch.create-pull-request",
			Verb:              "create-pull-request",
			Keys:              opts.GetKeys(opts.Config.Branches.CreatePullRequest),
			Handler:           self.withItem(self.handleCreatePullRequest),
			GetDisabledReason: self.require(self.singleItemSelected(self.branchTracksRemote)),
			Description:       self.c.Tr.CreatePullRequest,
		},
		{
			CommandID:         "branch.pull-request-menu",
			Verb:              "pull-request-options",
			Keys:              opts.GetKeys(opts.Config.Branches.ViewPullRequestOptions),
			Handler:           self.withItem(self.handleCreatePullRequestMenu),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.PullRequestChooseBranches,
			OpensMenu:         true,
		},
		{
			CommandID:         "branch.open-pull-request",
			Verb:              "open-pull-request",
			Keys:              opts.GetKeys(opts.Config.Branches.OpenPullRequestInBrowser),
			Handler:           self.withItem(self.openPRInBrowser),
			GetDisabledReason: self.require(self.singleItemSelected(self.branchHasPR)),
			Description:       self.c.Tr.OpenPullRequestInBrowser,
		},
		{
			CommandID:         "branch.copy-pull-request-url",
			Verb:              "copy-url",
			Keys:              opts.GetKeys(opts.Config.Branches.CopyPullRequestURL),
			Handler:           self.copyPullRequestURL,
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.CopyPullRequestURL,
		},
		{
			CommandID:   "branch.checkout-by-name",
			Verb:        "checkout",
			Keys:        opts.GetKeys(opts.Config.Branches.CheckoutBranchByName),
			Handler:     self.checkoutByName,
			Description: self.c.Tr.CheckoutByName,
			Tooltip:     self.c.Tr.CheckoutByNameTooltip,
		},
		{
			CommandID:         "branch.force-checkout",
			Verb:              "force-checkout",
			Keys:              opts.GetKeys(opts.Config.Branches.ForceCheckoutBranch),
			Handler:           self.forceCheckout,
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.ForceCheckout,
			Tooltip:           self.c.Tr.ForceCheckoutTooltip,
		},
		{
			CommandID:         "branch.delete-menu",
			Verb:              "delete",
			Keys:              opts.GetKeys(opts.Config.Universal.Remove),
			Handler:           self.withItems(self.delete),
			GetDisabledReason: self.require(self.itemRangeSelected(self.branchesAreReal)),
			Description:       self.c.Tr.Delete,
			Tooltip:           self.c.Tr.BranchDeleteTooltip,
			OpensMenu:         true,
			DisplayOnScreen:   true,
		},
		// Fork: rebase and merge act on the captured ref, not on the rows, so they run with a log filter on.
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
			CommandID:         "branch.merge-selected-into-current",
			Verb:              "merge",
			Keys:              opts.GetKeys(opts.Config.Branches.MergeIntoCurrentBranch),
			Handler:           self.withItem(self.mergeSelected),
			GetDisabledReason: self.require(self.singleItemSelected(self.branchIsReal)),
			Description:       self.c.Tr.BranchSyncMergeSelectedIntoCurrent,
			DescriptionFunc: func() string {
				branches, _, _ := self.context().GetSelectedItems()
				if len(branches) == 1 && branches[0].Head {
					return mergeTrackingLabel
				}
				return self.c.Tr.BranchSyncMergeSelectedIntoCurrent
			},
			Tooltip:         self.c.Tr.MergeBranchTooltip,
			DisplayOnScreen: true,
			OpensMenu:       true,
		},
		{
			CommandID:         "branch.fast-forward-selected",
			Verb:              "fast-forward",
			Keys:              opts.GetKeys(opts.Config.Branches.FastForward),
			Handler:           self.withItems(self.fastForward),
			GetDisabledReason: self.require(self.itemRangeSelected(self.branchesAreReal)),
			Description:       self.c.Tr.BranchSyncFastForwardSelected,
			// Fork: prompt-free fast-forward to each branch's local upstream ref
			// (roadmap item 16). No fetch, no review menu and no reset of diverged
			// history.
			Tooltip: self.c.Tr.BranchSyncFastForwardTooltip,
		},
		{
			CommandID:         "tag.create-at-selection",
			Verb:              "create-tag",
			Keys:              opts.GetKeys(opts.Config.Branches.CreateTag),
			Handler:           self.withItem(self.createTag),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.NewTag,
		},
		{
			CommandID:   "branch.sort-menu",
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
			GetDisabledReason: self.resetSelectionReason,
			Description:       self.c.Tr.BranchSyncResetCurrentToSelected,
			OpensMenu:         true,
			DisplayOnScreen:   true,
		},
		{
			CommandID:         "branch.rename",
			Verb:              "rename",
			Keys:              opts.GetKeys(opts.Config.Branches.RenameBranch),
			Handler:           self.withItem(self.rename),
			GetDisabledReason: self.require(self.singleItemSelected(self.branchIsReal)),
			Description:       self.c.Tr.RenameBranch,
		},
		{
			CommandID:         "branch.upstream-menu",
			Verb:              "set-upstream",
			Keys:              opts.GetKeys(opts.Config.Branches.SetUpstream),
			Handler:           self.withItem(self.viewUpstreamOptions),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.ViewBranchUpstreamOptions,
			Tooltip:           self.c.Tr.ViewBranchUpstreamOptionsTooltip,
			ShortDescription:  self.c.Tr.Upstream,
			OpensMenu:         true,
			DisplayOnScreen:   true,
		},
		{
			CommandID: "diff.ref.external",
			Verb:      "external-diff-context",
			Keys:      opts.GetKeys(opts.Config.Universal.OpenDiffTool),
			Handler: self.withItem(func(selectedBranch *models.Branch) error {
				return self.c.Helpers().Diff.OpenDiffToolForRef(selectedBranch)
			}),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.OpenDiffTool,
		},
	}))
}

func (self *BranchesController) GetOnRenderToMain() func() {
	return func() {
		var task types.UpdateTask
		branch := self.context().GetSelected()
		if branch == nil {
			task = types.NewRenderStringTask(self.c.Tr.NoBranchesThisRepo)
		} else {
			cmdObj := self.c.Git().Branch.GetGraphCmdObj(branch.FullRefName())

			commandTask := types.NewRunCommandTask(cmdObj.GetCmd())
			task = commandTask

			pr, ok := self.c.Helpers().Host.PullRequestForBranch(branch.Name)
			if ok && presentation.ShouldShowPrForBranch(pr, branch.Name, self.c.UserConfig()) {
				header := presentation.FormatPullRequestHeader(pr, self.c.Tr)
				commandTask.Prefix = types.PrefixForWidth(func(width int) string {
					return header + strings.Repeat("─", width) + "\n"
				})
			}
		}

		self.c.RenderToMainViews(types.RefreshMainOpts{
			Pair: self.c.MainViewPairs().Normal,
			Main: &types.ViewUpdateOpts{
				Title: self.c.Tr.LogTitle,
				Task:  task,
			},
		})
	}
}

func (self *BranchesController) viewUpstreamOptions(selectedBranch *models.Branch) error {
	name := selectedBranch.Name
	// Fork: replace the upstream live-selection menu with a captured target so
	// worker results and later callbacks remain bound to this branch and repo.
	return self.showCapturedUpstreamOptions(name)
}

func (self *BranchesController) Context() types.Context {
	return self.context()
}

func (self *BranchesController) context() *context.BranchesContext {
	return self.c.Contexts().Branches
}

func (self *BranchesController) press(selectedBranch *models.Branch) error {
	if selectedBranch == self.c.Helpers().Refs.GetCheckedOutRef() {
		return fmt.Errorf(self.c.Tr.BranchAlreadyCurrent, selectedBranch.Name)
	}

	worktreeForRef, ok := self.worktreeForBranch(selectedBranch)
	if ok && !worktreeForRef.IsCurrent {
		return self.promptToCheckoutWorktree(worktreeForRef)
	}

	self.c.LogAction(self.c.Tr.Actions.CheckoutBranch)
	return self.c.Helpers().Refs.CheckoutRef(selectedBranch.Name, types.CheckoutRefOptions{})
}

func (self *BranchesController) notPulling() *types.DisabledReason {
	currentBranch := self.c.Helpers().Refs.GetCheckedOutRef()
	if currentBranch != nil {
		op := self.c.State().GetItemOperation(currentBranch)
		if op == types.ItemOperationFastForwarding || op == types.ItemOperationPulling {
			return &types.DisabledReason{Text: self.c.Tr.CantCheckoutBranchWhilePulling}
		}
	}

	return nil
}

func (self *BranchesController) worktreeForBranch(branch *models.Branch) (*models.Worktree, bool) {
	return git_commands.WorktreeForBranch(branch, self.c.Model().Worktrees)
}

func (self *BranchesController) promptToCheckoutWorktree(worktree *models.Worktree) error {
	prompt := utils.ResolvePlaceholderString(self.c.Tr.AlreadyCheckedOutByWorktree, map[string]string{
		"worktreeName": worktree.Name,
	})

	return self.c.ConfirmIf(!self.c.UserConfig().Gui.SkipSwitchWorktreeOnCheckoutWarning, types.ConfirmOpts{
		Title:  self.c.Tr.SwitchToWorktree,
		Prompt: prompt,
		HandleConfirm: func() error {
			return self.c.Helpers().Worktree.Switch(worktree, context.LOCAL_BRANCHES_CONTEXT_KEY)
		},
	})
}

func (self *BranchesController) handleCreatePullRequest(selectedBranch *models.Branch) error {
	if reason := self.branchTracksRemote(selectedBranch); reason != nil {
		return errors.New(reason.Text)
	}
	return self.createPullRequest(selectedBranch.UpstreamBranch, "")
}

func (self *BranchesController) handleCreatePullRequestMenu(selectedBranch *models.Branch) error {
	checkedOutBranch := self.c.Helpers().Refs.GetCheckedOutRef()

	return self.createPullRequestMenu(selectedBranch, checkedOutBranch)
}

// getPullRequestURL returns the URL of the selected branch's pull request, or the URL that creates
// one, and whether the pull request exists.
func (self *BranchesController) getPullRequestURL() (string, bool, error) {
	branch := self.context().GetSelected()
	if pr, ok := self.c.Helpers().Host.PullRequestForBranch(branch.Name); ok {
		return pr.Url, true, nil
	}

	branchExistsOnRemote := self.c.Git().Remote.CheckRemoteBranchExists(branch.Name)

	if !branchExistsOnRemote {
		return "", false, fmt.Errorf(self.c.Tr.PullRequestNotOnOrigin, branch.Name)
	}

	url, err := self.c.Helpers().Host.GetPullRequestURL(branch.Name, "")
	return url, false, err
}

// pullRequestCopiedToast says what was copied: the URL of the pull request, or the URL that creates one.
func pullRequestCopiedToast(tr *i18n.TranslationSet, exists bool) string {
	if exists {
		return tr.PullRequestURLCopiedToClipboard
	}
	return tr.CopiedCreatePullRequestURLToast
}

// Fork: the toast says whether the URL is the pull request's or the one that creates it.
func (self *BranchesController) copyPullRequestURL() error {
	url, exists, err := self.getPullRequestURL()
	if err != nil {
		return err
	}
	self.c.LogAction(self.c.Tr.Actions.CopyPullRequestURL)
	if err := self.c.OS().CopyToClipboard(url); err != nil {
		return err
	}

	self.c.Toast(pullRequestCopiedToast(self.c.Tr, exists))

	return nil
}

func (self *BranchesController) forceCheckout() error {
	branch := self.context().GetSelected()
	message := self.c.Tr.SureForceCheckout
	title := self.c.Tr.ForceCheckoutBranch

	self.c.Confirm(types.ConfirmOpts{
		Title:  title,
		Prompt: message,
		HandleConfirm: func() error {
			self.c.LogAction(self.c.Tr.Actions.ForceCheckoutBranch)
			// Fork: the checkout runs on a worker, so that the submodules can follow it.
			git, generation := self.c.Git(), self.c.State().GetRepoGeneration()
			return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{Message: self.c.Tr.CheckingOutStatus}, func(task gocui.Task) error {
				follow := helpers.CaptureSubmodules(self.c.HelperCommon, git, generation)
				if err := git.Branch.Checkout(branch.Name, git_commands.CheckoutOptions{Force: true}); err != nil {
					return err
				}
				follow.Follow(task, nil)
				self.c.RefreshFromWorker(types.RefreshOptions{})
				follow.Report()
				return nil
			})
		},
	})

	return nil
}

func (self *BranchesController) checkoutByName() error {
	// Fork: the repository and the selected creation source are captured when
	// the prompt opens; the name is classified and dispatched by
	// CheckoutByNameFlow, which never runs upstream's plain `git checkout`.
	flow := self.c.Helpers().Refs.CaptureCheckoutByName(self.context().GetSelected())
	self.c.Prompt(types.PromptOpts{
		Title:               self.c.Tr.BranchName + ":",
		FindSuggestionsFunc: self.c.Helpers().Suggestions.GetRefsSuggestionsFunc(),
		HandleClose:         flow.CheckRepository,
		HandleConfirm: func(response string) error {
			// Fork: see CheckoutByNameFlow.Confirm in fork_checkout_by_name.go.
			return flow.Confirm(response)
		},
	})
	return nil
}

func (self *BranchesController) delete(branches []*models.Branch) error {
	// Fork: capture literal source refs and repository identity before nested
	// deletion choices; occupied branches never detach/remove another worktree.
	refs := make([]string, len(branches))
	for i, branch := range branches {
		refs[i] = branch.FullRefName()
	}
	return helpers.DeleteSelectedLocalBranches(self.c.HelperCommon, refs)
}

func (self *BranchesController) mergeSelected(branch *models.Branch) error {
	if branch.Head {
		return helpers.MergeFetchedTracking(self.c.HelperCommon, branch.FullRefName())
	}
	return self.c.Helpers().MergeAndRebase.MergeRefIntoCheckedOutBranch(branch.FullRefName())
}

func (self *BranchesController) rebase(branch *models.Branch) error {
	// Fork: use a literal full ref for captured source/current-HEAD review.
	return self.c.Helpers().MergeAndRebase.RebaseOntoRef(branch.FullRefName())
}

func (self *BranchesController) fastForward(branches []*models.Branch) error {
	// Fork: replaces cached-tip forwarding and the fetch-review route with
	// captured fast-forwards to local upstream refs; see
	// branch_sync_fast_forward_flow.go.
	names := lo.Map(branches, func(branch *models.Branch, _ int) string { return branch.Name })
	return self.fastForwardCapturedBranches(names)
}

func (self *BranchesController) createTag(branch *models.Branch) error {
	return self.c.Helpers().Tags.OpenCreateTagPrompt(branch.FullRefName(), func() {})
}

func (self *BranchesController) createSortMenu() error {
	return self.c.Helpers().Refs.CreateSortOrderMenu(
		[]string{"recency", "alphabetical", "date"},
		self.c.Tr.SortOrderLocalTitle,
		self.c.Tr.SortOrderPromptLocalBranches,
		func(sortOrder string) error {
			if self.c.UserConfig().Git.LocalBranchSortOrder != sortOrder {
				self.c.UserConfig().Git.LocalBranchSortOrder = sortOrder
				self.c.Contexts().Branches.SetSelection(0)
				self.c.Refresh(types.RefreshOptions{Scope: []types.RefreshableView{types.BRANCHES}})
				return nil
			}
			return nil
		},
		self.c.UserConfig().Git.LocalBranchSortOrder)
}

func (self *BranchesController) createResetMenu(selectedBranch *models.Branch) error {
	// Fork: retain current-HEAD reset modes but bind the source, HEAD and repo
	// across menu/worker callbacks instead of resolving a live ref at execution.
	return helpers.ResetCurrentToCapturedSource(self.c.HelperCommon, selectedBranch.Name, selectedBranch.FullRefName())
}

func (self *BranchesController) rename(branch *models.Branch) error {
	// Fork: replace implicit sanitization and live callbacks with a literal,
	// repository-pinned rename reviewed against the selected branch's exact tip.
	return self.renameCapturedBranch(branch.Name)
}

func (self *BranchesController) newBranch(selectedBranch *models.Branch) error {
	return self.c.Helpers().Refs.NewBranch(selectedBranch.FullRefName(), selectedBranch.RefName(), "")
}

func (self *BranchesController) createPullRequestMenu(selectedBranch *models.Branch, checkedOutBranch *models.Branch) error {
	menuItems := make([]*types.MenuItem, 0, 4)

	fromToLabelColumns := func(from string, to string) []string {
		return []string{fmt.Sprintf("%s → %s", from, to)}
	}

	menuItemsForBranch := func(branch *models.Branch) []*types.MenuItem {
		return []*types.MenuItem{
			{
				CommandID:      "branch.create-pull-request",
				Verb:           "create-pull-request",
				LabelColumns:   fromToLabelColumns(promptmark.Branch(branch.Name), self.c.Tr.DefaultBranch), // Fork: branch names are marked (fork_prompt_marks.go).
				DisabledReason: self.branchTracksRemote(branch),
				OnPress: func() error {
					return self.handleCreatePullRequest(branch)
				},
			},
			{
				CommandID:      "branch.create-pull-request-to-chosen-target",
				Verb:           "create-pull-request",
				LabelColumns:   fromToLabelColumns(promptmark.Branch(branch.Name), self.c.Tr.SelectBranch), // Fork: branch names are marked (fork_prompt_marks.go).
				DisabledReason: self.branchTracksRemote(branch),
				OnPress: func() error {
					if len(self.c.Model().Remotes) == 1 {
						toRemote := self.c.Model().Remotes[0].Name
						self.c.Log.Debugf("PR will target the only existing remote '%s'", toRemote)
						return self.promptForTargetBranchNameAndCreatePullRequest(branch, toRemote)
					}

					// The fork uses configured remotes in place of the upstream free-text prompt.
					return forkRemotePicker(self.c, self.c.Tr.SelectTargetRemote, "origin", false, nil, func(toRemote string) error {
						self.c.Log.Debugf("PR will target remote '%s'", toRemote)
						return self.promptForTargetBranchNameAndCreatePullRequest(branch, toRemote)
					})
				},
			},
		}
	}

	if selectedBranch != checkedOutBranch {
		menuItems = append(menuItems,
			&types.MenuItem{
				CommandID:      "branch.create-pull-request-current-to-selected",
				Verb:           "create-pull-request",
				LabelColumns:   fromToLabelColumns(promptmark.Branch(checkedOutBranch.Name), promptmark.Branch(selectedBranch.Name)), // Fork: branch names are marked (fork_prompt_marks.go).
				DisabledReason: firstDisabledReason(self.branchTracksRemote(checkedOutBranch), self.branchTracksRemote(selectedBranch)),
				OnPress: func() error {
					return self.createPullRequest(checkedOutBranch.UpstreamBranch, selectedBranch.UpstreamBranch)
				},
			},
		)
		menuItems = append(menuItems, menuItemsForBranch(checkedOutBranch)...)
	}

	menuItems = append(menuItems, menuItemsForBranch(selectedBranch)...)

	return self.c.Menu(types.CreateMenuOptions{Title: fmt.Sprint(self.c.Tr.CreatePullRequestOptions), Items: menuItems})
}

func (self *BranchesController) promptForTargetBranchNameAndCreatePullRequest(fromBranch *models.Branch, toRemote string) error {
	remoteDoesNotExist := lo.NoneBy(self.c.Model().Remotes, func(remote *models.Remote) bool {
		return remote.Name == toRemote
	})
	if remoteDoesNotExist {
		return fmt.Errorf(self.c.Tr.NoValidRemoteName, toRemote)
	}

	self.c.Prompt(types.PromptOpts{
		Title:               fmt.Sprintf(self.c.Tr.PullRequestTargetBranch, toRemote),
		FindSuggestionsFunc: self.c.Helpers().Suggestions.GetRemoteBranchesForRemoteSuggestionsFunc(toRemote),
		HandleConfirm: func(toBranch string) error {
			self.c.Log.Debugf("PR will target branch '%s' on remote '%s'", toBranch, toRemote)
			return self.createPullRequest(fromBranch.UpstreamBranch, toBranch)
		},
	})

	return nil
}

func (self *BranchesController) createPullRequest(from string, to string) error {
	url, err := self.c.Helpers().Host.GetPullRequestURL(from, to)
	if err != nil {
		return err
	}

	self.c.LogAction(self.c.Tr.Actions.OpenPullRequest)

	if err := self.c.OS().OpenLink(url); err != nil {
		return err
	}

	return nil
}

func (self *BranchesController) branchIsReal(branch *models.Branch) *types.DisabledReason {
	if !branch.IsRealBranch() {
		return &types.DisabledReason{Text: self.c.Tr.SelectedItemIsNotABranch}
	}

	return nil
}

// branchTracksRemote disables a pull request for a branch that does not track a remote
// branch, since the pull request is made from the remote branch.
func (self *BranchesController) branchTracksRemote(branch *models.Branch) *types.DisabledReason {
	if !branch.IsTrackingRemote() {
		return &types.DisabledReason{Text: fmt.Sprintf(self.c.Tr.PullRequestNoRemoteBranch, branch.Name)}
	}
	return nil
}

// firstDisabledReason is the first of reasons that is set, so that a command names the first
// branch that cannot be used.
func firstDisabledReason(reasons ...*types.DisabledReason) *types.DisabledReason {
	for _, reason := range reasons {
		if reason != nil {
			return reason
		}
	}
	return nil
}

func (self *BranchesController) branchHasPR(branch *models.Branch) *types.DisabledReason {
	return self.c.Helpers().Host.NoPullRequestDisabledReason(branch.Name)
}

func (self *BranchesController) openPRInBrowser(branch *models.Branch) error {
	pr, ok := self.c.Helpers().Host.PullRequestForBranch(branch.Name)
	if !ok {
		// Should be guarded against by the DisabledReason check, but be defensive in case
		// PullRequestsMap was updated concurrently by a background refresh
		return errors.New(self.c.Tr.NoPullRequestForBranch)
	}

	self.c.LogAction(self.c.Tr.Actions.OpenPullRequest)

	return self.c.OS().OpenLink(pr.Url)
}

func (self *BranchesController) branchesAreReal(selectedBranches []*models.Branch, startIdx int, endIdx int) *types.DisabledReason {
	if !lo.EveryBy(selectedBranches, func(branch *models.Branch) bool {
		return branch.IsRealBranch()
	}) {
		return &types.DisabledReason{Text: self.c.Tr.SelectedItemIsNotABranch}
	}

	return nil
}

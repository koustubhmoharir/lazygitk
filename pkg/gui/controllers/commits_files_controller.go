package controllers

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/commands/patch"
	"github.com/jesseduffield/lazygit/pkg/constants"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/mergegit"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/samber/lo"
)

type CommitFilesController struct {
	baseController
	*ListControllerTrait[*filetree.CommitFileNode]
	c *ControllerCommon

	// what this panel offers on the diff it shows in the focused main view
	diffActions *CommitDiffActions

	// Fork: the last title of a file's diff, by the versions it compares (fork_commit_builtin_diff.go).
	lastDiffTitle struct{ versions, title string }
}

var _ types.IController = &CommitFilesController{}

func NewCommitFilesController(
	c *ControllerCommon,
) *CommitFilesController {
	controller := &CommitFilesController{
		baseController: baseController{},
		c:              c,
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().CommitFiles,
			c.Contexts().CommitFiles.GetSelected,
			c.Contexts().CommitFiles.GetSelectedItems,
		),
	}
	controller.diffActions = NewCommitDiffActions(c, c.Contexts().CommitFiles, controller.diffTarget)
	return controller
}

// diffTarget is the commit whose files this panel is showing. Its main view shows the
// diff of that commit.
func (self *CommitFilesController) diffTarget() *commitDiffTarget {
	if self.context().GetRef() == nil && self.context().GetRefRange() == nil {
		return nil
	}
	from, to := self.context().GetFromAndToForDiff()
	return &commitDiffTarget{from: from, to: to, canRebase: self.context().GetCanRebase()}
}

func (self *CommitFilesController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	bindings := []*types.Binding{
		// Fork: file-list globs are independent of text and log filters.
		globBinding(self.c, self.context()),
		{
			Keys:        opts.GetKeys(opts.Config.Files.CopyFileInfoToClipboard),
			CommandID:   "history-file.copy-menu",
			Verb:        "copy",
			Handler:     self.openCopyMenu,
			Description: self.c.Tr.CopyToClipboardMenu,
			OpensMenu:   true,
		},
		{
			// Fork: restoreFiles replaces checkout, which also changed the index.
			Keys:              opts.GetKeys(opts.Config.CommitFiles.CheckoutCommitFile),
			CommandID:         "history-file.checkout",
			Verb:              "checkout",
			Handler:           self.restoreFiles,
			GetDisabledReason: self.require(self.itemsSelected()),
			Description:       "Restore files into Working", Tooltip: "Restore whole files without changing the index",
			DisplayOnScreen: true,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Remove),
			CommandID:         "commit.discard-file-changes",
			Verb:              "discard-from-commit",
			Handler:           self.withItems(self.discard),
			GetDisabledReason: self.require(self.itemsSelected(self.canDiscardFileChanges, self.changedFilesReason)),
			Description:       self.c.Tr.Discard,
			Tooltip:           self.c.Tr.DiscardOldFileChangeTooltip,
			DisplayOnScreen:   true,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.OpenFile),
			CommandID:         "file.open",
			Verb:              "open-file",
			Handler:           self.withItem(self.open),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.OpenFile,
			Tooltip:           self.c.Tr.OpenFileTooltip,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Edit),
			CommandID:         "file.edit",
			Verb:              "edit",
			Handler:           self.withItems(self.edit),
			GetDisabledReason: self.require(self.itemsSelected(self.canEditFiles)),
			Description:       self.c.Tr.Edit,
			Tooltip:           self.c.Tr.EditFileTooltip,
			DisplayOnScreen:   true,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.OpenDiffTool),
			CommandID:         "diff.history-file.external",
			Verb:              "external-diff-context",
			Handler:           self.withItem(self.openDiffTool),
			GetDisabledReason: self.require(self.singleItemSelected(self.changedFileReason)),
			Description:       self.c.Tr.HistoricalDiffStickyTool,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Select),
			CommandID:         "patch.toggle-file-selection",
			Verb:              "toggle-patch-selection",
			Handler:           self.withItems(self.toggleForPatch),
			GetDisabledReason: self.require(self.itemsSelected(self.changedFilesReason)),
			Description:       self.c.Tr.ToggleAddToPatch,
			Tooltip: utils.ResolvePlaceholderString(self.c.Tr.ToggleAddToPatchTooltip,
				map[string]string{"doc": constants.Links.Docs.CustomPatchDemo},
			),
			DisplayOnScreen: true,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Files.ToggleStagedAll),
			CommandID:         "patch.toggle-all-file-selection",
			Verb:              "toggle-all-patch-selection",
			Handler:           self.withItem(self.toggleAllForPatch),
			GetDisabledReason: self.require(self.changedRootReason),
			Description:       self.c.Tr.ToggleAllInPatch,
			Tooltip: utils.ResolvePlaceholderString(self.c.Tr.ToggleAllInPatchTooltip,
				map[string]string{"doc": constants.Links.Docs.CustomPatchDemo},
			),
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.GoInto),
			CommandID:         "navigation.open-history-file-diff",
			Verb:              "view-diff",
			Handler:           self.withItem(self.enter),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       self.c.Tr.FocusCommitFileDiff,
			Tooltip:           self.c.Tr.FocusCommitFileDiffTooltip,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Files.ToggleTreeView),
			CommandID:   "ui.file-tree.toggle",
			Verb:        "toggle-file-tree",
			Handler:     self.toggleTreeView,
			Description: self.c.Tr.ToggleTreeView,
			Tooltip:     self.c.Tr.ToggleTreeViewTooltip,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Files.CollapseAll),
			CommandID:         "ui.file-tree.collapse-all",
			Verb:              "collapse-all",
			Handler:           self.collapseAll,
			Description:       self.c.Tr.CollapseAll,
			Tooltip:           self.c.Tr.CollapseAllTooltip,
			GetDisabledReason: self.require(self.isInTreeMode),
		},
		{
			Keys:              opts.GetKeys(opts.Config.Files.ExpandAll),
			CommandID:         "ui.file-tree.expand-all",
			Verb:              "expand-all",
			Handler:           self.expandAll,
			Description:       self.c.Tr.ExpandAll,
			Tooltip:           self.c.Tr.ExpandAllTooltip,
			GetDisabledReason: self.require(self.isInTreeMode),
		},
	}

	// Fork: v b blames the selected file as the commit has it (fork_blame_open.go).
	bindings = append(bindings, self.blameCommitFileBinding())
	// Fork: directional tree actions are additive and never switch panes.
	bindings = append(bindings, treeNavigationBindings(
		self.c.Tr.CollapseTreeNode,
		self.c.Tr.ExpandTreeNode,
		self.context().CommitFileTreeViewModel,
		func() *filetree.Node[models.CommitFile] { return self.context().GetSelected().Raw() },
		self.context().SetSelection,
		func() { self.c.PostRefreshUpdate(self.context()) },
	)...)
	// Fork: the flat y copy menu's commit file actions (see fork_commit_files_copy.go).
	bindings = self.addFlatCopyBindings(bindings)
	// Fork direct-diff actions are additive; the existing sticky comparison remains available.
	historical := append(self.historicalDiffBindings(opts), self.reviewMergeBinding())
	return self.comparisonBindings(append(historical, bindings...))
}

func (self *CommitFilesController) context() *context.CommitFilesContext {
	return self.c.Contexts().CommitFiles
}

func (self *CommitFilesController) GetOnClick() func(opts gocui.ViewMouseBindingOpts) error {
	return func(opts gocui.ViewMouseBindingOpts) error {
		clickedIdx := self.context().GetSelectedLineIdx()
		node := self.context().CommitFileTreeViewModel.Get(clickedIdx)
		if node == nil || node.File != nil {
			return nil
		}

		// The arrow is at column visualDepth*2 (after indentation of 2 spaces per level).
		// Only treat clicks on the arrow and the trailing space as arrow clicks.
		visualDepth := self.context().CommitFileTreeViewModel.GetVisualDepth(clickedIdx)
		arrowStartCol := visualDepth * 2
		arrowEndCol := arrowStartCol + 1
		if opts.X < arrowStartCol || opts.X > arrowEndCol {
			return nil
		}

		self.context().CommitFileTreeViewModel.ToggleCollapsed(node.GetInternalPath())
		self.c.PostRefreshUpdate(self.context())

		return nil
	}
}

func (self *CommitFilesController) GetOnRenderToMain() func() {
	return func() {
		// Fork: an explicit comparison replaces the normal commit or sticky diff.
		if r := self.context().Comparison; r != nil {
			self.renderComparison(r)
			return
		}
		node := self.context().GetSelected()
		if node == nil {
			// Fork: upstream renders nothing here, which leaves the previous diff and custom
			// patch on screen, for example after a patch took a commit's last change.
			self.c.RenderToMainViews(types.RefreshMainOpts{
				Pair: self.c.MainViewPairs().Normal,
				Main: &types.ViewUpdateOpts{
					Title: self.c.Tr.Patch,
					Task:  types.NewRenderStringTask(filetree.EmptyListMessage(self.context(), self.c.Tr.NoChangedFiles)),
				},
				Secondary: secondaryPatchPanelUpdateOpts(self.c),
			})
			return
		}

		// Fork: in the full listing a file shows its content, not a diff (fork_commit_file_content.go).
		if self.renderFullListingFileContent(node) {
			return
		}

		// Fork: a folder or a submodule in the full listing shows its listing or commit
		// (fork_commit_folder.go).
		if self.renderFullListingFolderOrSubmodule(node) {
			return
		}

		// Fork: a changed file of the changed-files listing shows in the built-in view, when
		// that is shown (fork_commit_builtin_diff.go). Nothing above applies to it.
		if self.renderBuiltinFileDiff(node) {
			return
		}

		// Fork: a folder of the changed-files listing shows its files as a page in the built-in view
		// (fork_commit_files_folder.go).
		if self.renderCommitFilesFolderPage() {
			return
		}

		// Fork: a folder with no changed file in view shows the reason, never the whole commit's diff.
		paths := self.pathsForDiff(node)
		if len(paths) == 0 {
			self.c.RenderToMainViews(types.RefreshMainOpts{
				Pair: self.c.MainViewPairs().Normal,
				Main: &types.ViewUpdateOpts{
					Title:    self.c.Tr.Patch,
					SubTitle: self.c.Helpers().Diff.IgnoringWhitespaceSubTitle(),
					Task:     types.NewRenderStringTask(self.c.Tr.CommitFolderUnchanged),
				},
				Secondary: secondaryPatchPanelUpdateOpts(self.c),
			})
			return
		}

		from, to := self.context().GetFromAndToForDiff()
		from, reverse := self.c.Modes().Diffing.GetFromAndReverseArgsForDiff(from)

		cmdObj := self.c.Git().WorkingTree.ShowLiteralFileDiffCmdObj(from, to, reverse, paths, git_commands.DiffModeRaw)
		task := types.NewMainViewDiffTask(cmdObj.GetCmd())

		self.c.RenderToMainViews(types.RefreshMainOpts{
			Pair: self.c.MainViewPairs().Normal,
			Main: &types.ViewUpdateOpts{
				Title:    self.c.Tr.Patch,
				SubTitle: self.c.Helpers().Diff.IgnoringWhitespaceSubTitle(),
				Task:     task,
			},
			Secondary: secondaryPatchPanelUpdateOpts(self.c),
		})
	}
}

func (self *CommitFilesController) GetFocusedMainViewDiffSource() types.FocusedMainViewDiffSource {
	return self.diffActions
}

func (self *CommitFilesController) copyDiffToClipboard(paths []string, toastMessage string) error {
	from, to := self.context().GetFromAndToForDiff()
	from, reverse := self.c.Modes().Diffing.GetFromAndReverseArgsForDiff(from)

	// Fork: no paths means no changed file in view (a folder in the full listing), and
	// an empty pathspec would copy the whole commit, so the diff is empty instead.
	var diff string
	if len(paths) > 0 {
		// Fork: literal pathspecs, so a name such as a*.txt copies only that file's
		// diff; rename ends and directories are literal too (fork_literal_pathspecs.go).
		cmdObj := self.c.Git().WorkingTree.ShowLiteralFileDiffCmdObj(from, to, reverse, paths, git_commands.DiffModePlain)
		if r := self.context().Comparison; r != nil {
			if len(paths) == 1 && paths[0] == "." {
				paths = r.Paths
			}
			cmdObj = self.c.Git().WorkingTree.RevisionDiff(r.RevisionComparison, paths, git_commands.DiffModePlain)
		}
		var err error
		diff, err = cmdObj.RunForStdout()
		if err != nil {
			return err
		}
	}
	if err := self.c.OS().CopyToClipboard(diff); err != nil {
		return err
	}
	self.c.Toast(toastMessage)
	return nil
}

func (self *CommitFilesController) copyFileContentToClipboard(path string) error {
	_, to := self.context().GetFromAndToForDiff()
	if r := self.context().Comparison; r != nil && r.Right == "" {
		reader := newFileSideReader(self.c)
		side := types.FileRevision{Source: types.FileInWorkingTree, Path: path}
		stat, err := reader.Stat(side)
		if err != nil {
			return err
		}
		if stat.Mode != "100644" && stat.Mode != "100755" {
			return fmt.Errorf("no regular working file at %q", path)
		}
		text, err := reader.Read(side, stat)
		if err != nil {
			return err
		}
		return self.c.OS().CopyToClipboard(text)
	}
	cmdObj := self.c.Git().Commit.ShowFileContentCmdObj(to, path)
	diff, err := cmdObj.RunForStdout()
	if err != nil {
		return err
	}
	return self.c.OS().CopyToClipboard(diff)
}

// Fork: the items come from copyMenuItems (fork_commit_files_copy.go), which the flat
// y copy bindings share.
func (self *CommitFilesController) openCopyMenu() error {
	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.CopyToClipboardMenu,
		Items: self.copyMenuItems(),
	})
}

func (self *CommitFilesController) discard(selectedNodes []*filetree.CommitFileNode) error {
	// Fork: the commit is the one whose files this pane shows, and its targets are captured when the
	// command starts; see fork_history_target.go.
	_, to := self.context().GetFromAndToForDiff()
	target, err := captureHistoryTarget(self.c, to)
	if err != nil {
		return err
	}

	// Fork: only the changed files under the selection are discarded; unchanged ones are not. The
	// question names exactly those files; see fork_discard_from_commit_prompt.go.
	files := self.changedFilesUnder(normalisedSelectedCommitFileNodes(selectedNodes))
	prompt, err := self.discardFromCommitQuestion(target, files)
	if err != nil {
		return err
	}

	self.c.Confirm(types.ConfirmOpts{
		Title:  self.c.Tr.DiscardFileChangesTitle,
		Prompt: prompt,
		HandleConfirm: func() error {
			return self.c.WithWaitingStatusBlockingInput(types.WaitingStatusOpts{
				Message:              self.c.Tr.RebasingStatus,
				HideWorkingTreeState: true,
			}, func(gocui.Task) error {
				var filePaths []string
				for _, file := range files {
					// For a rename we discard both the new and the old path,
					// so that the new file is removed and the old one is
					// restored.
					filePaths = append(filePaths, file.Names()...)
				}

				// Fork: the start is reviewed for ignored files; see fork_rebase_ignored_review.go.
				// The patch is reset in finish, after the start, so that a refusal keeps it.
				return runWithIgnoredRebaseReview(self.c, func(_ *git_commands.RebaseCommands) error {
					if err := target.verify(); err != nil {
						return err
					}
					return self.c.Git().Rebase.DiscardOldFileChanges(target.targets.Commits, 0, filePaths)
				}, func(err error) error {
					// Reset the current patch if there is one.
					if self.c.Git().Patch.PatchBuilder.Active() {
						self.c.Git().Patch.PatchBuilder.Reset()
					}
					if err := self.c.Helpers().MergeAndRebase.CheckMergeOrRebase(err); err != nil {
						return err
					}

					self.c.OnUIThread(func() error {
						if self.context().RangeSelectEnabled() {
							self.context().GetList().CancelRangeSelect()
						}
						return nil
					})

					return nil
				})
			})
		},
	})

	return nil
}

func (self *CommitFilesController) canDiscardFileChanges(nodes []*filetree.CommitFileNode) *types.DisabledReason {
	parentContext := self.c.Context().Current().GetParentContext()
	if parentContext == nil || parentContext.GetKey() != context.LOCAL_COMMITS_CONTEXT_KEY {
		return &types.DisabledReason{
			Text:             self.c.Tr.CanOnlyDiscardFromLocalCommits,
			ShowErrorInPanel: true,
		}
	}

	if self.c.Contexts().LocalCommits.AreMultipleItemsSelected() {
		return &types.DisabledReason{
			Text:             self.c.Tr.CannotDiscardFromMultipleCommits,
			ShowErrorInPanel: true,
		}
	}

	if self.c.Git().Status.WorkingTreeState().Any() {
		return &types.DisabledReason{
			Text:             self.c.Tr.CantPatchWhileRebasingError,
			ShowErrorInPanel: true,
		}
	}

	return nil
}

func (self *CommitFilesController) open(node *filetree.CommitFileNode) error {
	return self.c.Helpers().Diff.OpenFileOfDiff(node.GetPath())
}

func (self *CommitFilesController) edit(nodes []*filetree.CommitFileNode) error {
	return self.c.Helpers().Diff.EditFilesOfDiff(lo.FilterMap(nodes,
		func(node *filetree.CommitFileNode, _ int) (string, bool) {
			return node.GetPath(), node.IsFile()
		}))
}

func (self *CommitFilesController) canEditFiles(nodes []*filetree.CommitFileNode) *types.DisabledReason {
	if lo.NoneBy(nodes, func(node *filetree.CommitFileNode) bool { return node.IsFile() }) {
		return &types.DisabledReason{
			Text:             self.c.Tr.ErrCannotEditDirectory,
			ShowErrorInPanel: true,
		}
	}

	return nil
}

func (self *CommitFilesController) openDiffTool(node *filetree.CommitFileNode) error {
	from, to := self.context().GetFromAndToForDiff()
	reverse := false
	if self.context().Comparison == nil {
		from, reverse = self.c.Modes().Diffing.GetFromAndReverseArgsForDiff(from)
	} else if from == git_commands.ComparisonIndex {
		from = ""
	}
	// Fork: literal pathspecs, so the selected name opens only that file
	// (fork_literal_pathspecs.go).
	cmd := self.c.Git().Diff.OpenLiteralDiffToolCmdObj(
		git_commands.DiffToolCmdOptions{
			Filepath:    node.GetPath(),
			FromCommit:  from,
			ToCommit:    to,
			Reverse:     reverse,
			IsDirectory: !node.IsFile(),
			Staged:      false,
		})
	// Fork: no tool configured asks the user first (fork_external_tool.go).
	return self.c.Helpers().ExternalTool.WithExternalTool(git_commands.ExternalToolDiff, func(apply func(*oscommands.CmdObj) error) error {
		if err := apply(cmd); err != nil {
			return err
		}
		_, err := self.c.RunSubprocess(cmd)
		return err
	}, nil)
}

func (self *CommitFilesController) toggleForPatch(selectedNodes []*filetree.CommitFileNode) error {
	if self.c.UserConfig().Git.DiffContextSize == 0 {
		return fmt.Errorf(self.c.Tr.Actions.NotEnoughContextForCustomPatch,
			self.c.CommandKeyLabel("diff.context.increase", ""))
	}

	refName := self.context().GetRef().RefName()

	toggle := func() error {
		return self.c.WithWaitingStatus(self.c.Tr.UpdatingPatch, func(gocui.Task) error {
			selectedNodes = normalisedSelectedCommitFileNodes(selectedNodes)
			// Fork: only the changed files under the selection can be in the patch.
			changedFiles := self.changedFilesUnder(selectedNodes)

			// Find if any file in the selection is unselected or partially added
			adding := lo.SomeBy(changedFiles, func(file *models.CommitFile) bool {
				fileStatus := self.c.Git().Patch.PatchBuilder.GetFileStatus(file.Path, refName)
				return fileStatus == patch.PART || fileStatus == patch.UNSELECTED
			})

			patchOperationFunction := self.c.Git().Patch.PatchBuilder.RemoveFile

			if adding {
				patchOperationFunction = self.c.Git().Patch.PatchBuilder.AddFileWhole
			}

			for _, file := range changedFiles {
				if err := patchOperationFunction(file.Path, file.PreviousPath); err != nil {
					return err
				}
			}

			if self.c.Git().Patch.PatchBuilder.IsEmpty() {
				self.c.Git().Patch.PatchBuilder.Reset()
			}

			self.c.OnUIThread(func() error {
				self.c.PostRefreshUpdate(self.context())
				return nil
			})

			return nil
		})
	}

	from, to, reverse := self.currentFromToReverseForPatchBuilding()
	mustDiscardPatch := self.c.Git().Patch.PatchBuilder.Active() && self.c.Git().Patch.PatchBuilder.NewPatchRequired(from, to, reverse)
	return self.c.ConfirmIf(mustDiscardPatch, types.ConfirmOpts{
		Title:  self.c.Tr.DiscardPatch,
		Prompt: self.c.Tr.DiscardPatchConfirm,
		HandleConfirm: func() error {
			if mustDiscardPatch {
				self.c.Git().Patch.PatchBuilder.Reset()
			}

			if !self.c.Git().Patch.PatchBuilder.Active() {
				if err := self.startPatchBuilder(); err != nil {
					return err
				}
			}

			return toggle()
		},
	})
}

func (self *CommitFilesController) toggleAllForPatch(_ *filetree.CommitFileNode) error {
	root := self.context().CommitFileTreeViewModel.GetRoot()
	return self.toggleForPatch([]*filetree.CommitFileNode{root})
}

func (self *CommitFilesController) startPatchBuilder() error {
	commitFilesContext := self.context()

	canRebase := commitFilesContext.GetCanRebase()
	from, to, reverse := self.currentFromToReverseForPatchBuilding()

	self.c.Git().Patch.PatchBuilder.Start(from, to, reverse, canRebase)
	return nil
}

func (self *CommitFilesController) currentFromToReverseForPatchBuilding() (string, string, bool) {
	commitFilesContext := self.context()

	from, to := commitFilesContext.GetFromAndToForDiff()
	from, reverse := self.c.Modes().Diffing.GetFromAndReverseArgsForDiff(from)
	return from, to, reverse
}

func (self *CommitFilesController) enter(node *filetree.CommitFileNode) error {
	if node.File == nil {
		return self.handleToggleCommitFileDirCollapsed(node)
	}

	if r := self.context().Comparison; r != nil && r.Merge != nil {
		return self.c.IGetHelpers.(interface {
			FocusMerge(*mergegit.ReviewSet, string) error
		}).FocusMerge(r.Merge, node.File.Path)
	}
	return focusMainView(self.c, self.context(), -1)
}

func (self *CommitFilesController) GetOnDoubleClick() func() error {
	return self.withItemGraceful(self.enter)
}

func (self *CommitFilesController) handleToggleCommitFileDirCollapsed(node *filetree.CommitFileNode) error {
	self.context().CommitFileTreeViewModel.ToggleCollapsed(node.GetInternalPath())

	self.c.PostRefreshUpdate(self.context())

	return nil
}

// NOTE: this is very similar to handleToggleFileTreeView, could be DRY'd with generics
func (self *CommitFilesController) toggleTreeView() error {
	self.context().CommitFileTreeViewModel.ToggleShowTree()

	self.c.PostRefreshUpdate(self.context())
	return nil
}

func (self *CommitFilesController) collapseAll() error {
	self.context().CommitFileTreeViewModel.CollapseAll()

	self.c.PostRefreshUpdate(self.context())

	return nil
}

func (self *CommitFilesController) expandAll() error {
	self.context().CommitFileTreeViewModel.ExpandAll()

	self.c.PostRefreshUpdate(self.context())

	return nil
}

func (self *CommitFilesController) pathsForDiff(node *filetree.CommitFileNode) []string {
	// Fork: the full listing passes only the changed files (fork_commit_file_listing_commands.go).
	if self.context().IsFullListing() {
		return self.fullListingDiffPaths(node)
	}
	return diffPathsForNode(
		node.Raw(), self.context().GetRoot().Raw(), self.c.Model().CommitFiles, self.context().IsPathFiltered())
}

// NOTE: these functions are identical to those in files_controller.go (except for types) and
// could also be cleaned up with some generics
func normalisedSelectedCommitFileNodes(selectedNodes []*filetree.CommitFileNode) []*filetree.CommitFileNode {
	return lo.Filter(selectedNodes, func(node *filetree.CommitFileNode, _ int) bool {
		return !isDescendentOfSelectedCommitFileNodes(node, selectedNodes)
	})
}

func isDescendentOfSelectedCommitFileNodes(node *filetree.CommitFileNode, selectedNodes []*filetree.CommitFileNode) bool {
	nodePath := node.GetInternalPath()

	for _, selectedNode := range selectedNodes {
		if selectedNode.IsFile() {
			continue
		}

		selectedNodePath := selectedNode.GetInternalPath()

		if strings.HasPrefix(nodePath, selectedNodePath+"/") {
			return true
		}
	}
	return false
}

func (self *CommitFilesController) isInTreeMode() *types.DisabledReason {
	if !self.context().CommitFileTreeViewModel.InTreeMode() {
		return &types.DisabledReason{Text: self.c.Tr.DisabledInFlatView}
	}

	return nil
}

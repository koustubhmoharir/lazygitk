package controllers

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: the All files list, which v f in Files opens in place of Files (see context/fork_all_files.go
// and controllers/helpers/fork_all_files_helper.go). Its keys are those of Files that make sense for
// every file of the working tree; every other command of Files is not offered here.

// AllFilesController is the list's controller.
type AllFilesController struct {
	baseController
	*ListControllerTrait[*filetree.FileNode]
	c *ControllerCommon
	// files is Files' controller, whose staging and ignoring commands this list shares.
	files *FilesController
}

var _ types.IController = &AllFilesController{}

func NewAllFilesController(c *ControllerCommon, files *FilesController) *AllFilesController {
	return &AllFilesController{
		c:     c,
		files: files,
		ListControllerTrait: NewListControllerTrait(
			c,
			c.Contexts().AllFiles,
			c.Contexts().AllFiles.GetSelected,
			c.Contexts().AllFiles.GetSelectedItems,
		),
	}
}

// openAllFiles shows the list of every file in place of Files, with the folders closed down to the
// selected file of Files, which is selected here too.
func openAllFiles(c *ControllerCommon) error {
	files := c.Contexts().Files
	selectedPath := ""
	if node := files.GetSelected(); node != nil {
		selectedPath = node.GetInternalPath()
	}

	list := c.Contexts().AllFiles
	list.SetParentContext(files)
	c.Helpers().AllFiles.Show(selectedPath, func() {
		// The focus may have moved to another list while this one was read.
		if c.Context().CurrentSide().GetKey() != files.GetKey() {
			c.Helpers().AllFiles.Leave()
			return
		}
		c.Context().Push(list, types.OnFocusOpts{})
	})
	return nil
}

func (self *AllFilesController) context() *context.AllFilesContext {
	return self.c.Contexts().AllFiles
}

func (self *AllFilesController) GetKeybindings(opts types.KeybindingsOpts) []*types.Binding {
	tr := self.c.Tr
	bindings := []*types.Binding{
		globBinding(self.c, self.context()),
		// Fork: Space stages as in Files, and asks first about an ignored file (fork_all_files_stage.go).
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Select),
			CommandID:         "file.toggle-stage",
			Verb:              "toggle-stage",
			Handler:           self.withItems(self.toggleStage),
			GetDisabledReason: self.require(self.itemsSelected(self.canToggleStage)),
			Description:       tr.Stage,
			Tooltip:           tr.StageTooltip,
			DisplayOnScreen:   true,
		},
		// Fork: x deletes ignored files from disk, which is Files' discard key (fork_all_files_delete.go).
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Remove),
			CommandID:         "file.delete-ignored",
			Verb:              "delete-ignored",
			Handler:           self.withItem(self.deleteIgnored),
			GetDisabledReason: self.require(self.singleItemSelected(self.canDeleteIgnored)),
			Description:       tr.DeleteIgnoredFiles,
			DisplayOnScreen:   true,
		},
		// Fork: i is Files' menu, with the ignored rows' ignore and exclude disabled (ignoreMenu).
		{
			Keys:              opts.GetKeys(opts.Config.Files.IgnoreFile),
			CommandID:         "file.ignore-menu",
			Verb:              "ignore",
			Handler:           self.withItem(self.ignoreMenu),
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       tr.Actions.IgnoreExcludeFile,
			OpensMenu:         true,
		},
		// Fork: v i says why the row is ignored (fork_ignore_explain.go).
		explainIgnoreBinding(self.c,
			self.withItem(func(node *filetree.FileNode) error { return explainIgnore(self.c, node) }),
			self.require(self.singleItemSelected())),
		{
			Keys:        opts.GetKeys(opts.Config.Files.OpenStatusFilter),
			CommandID:   "file.filter-menu",
			Verb:        "filter",
			Handler:     self.handleStatusFilterPressed,
			Description: tr.FileFilter,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.GoInto),
			CommandID:         "file.enter",
			Verb:              "enter-file",
			Handler:           self.enter,
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       tr.FileEnter,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.Edit),
			CommandID:         "file.edit",
			Verb:              "edit",
			Handler:           self.withItems(self.edit),
			GetDisabledReason: self.require(self.itemsSelected(self.canEditFiles)),
			Description:       tr.Edit,
			Tooltip:           tr.EditFileTooltip,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Universal.OpenFile),
			CommandID:         "file.open",
			Verb:              "open-file",
			Handler:           self.open,
			GetDisabledReason: self.require(self.singleItemSelected()),
			Description:       tr.OpenFile,
			Tooltip:           tr.OpenFileTooltip,
		},
		{
			Keys:        opts.GetKeys(opts.Config.Files.ToggleTreeView),
			CommandID:   "ui.file-tree.toggle",
			Verb:        "toggle-file-tree",
			Handler:     self.withRedraw(self.context().ToggleShowTree),
			Description: tr.ToggleTreeView,
			Tooltip:     tr.ToggleTreeViewTooltip,
		},
		{
			Keys:              opts.GetKeys(opts.Config.Files.CollapseAll),
			CommandID:         "ui.file-tree.collapse-all",
			Verb:              "collapse-all",
			Handler:           self.collapseAll,
			Description:       tr.CollapseAll,
			Tooltip:           tr.CollapseAllTooltip,
			GetDisabledReason: self.require(self.isInTreeMode),
		},
		{
			Keys:              opts.GetKeys(opts.Config.Files.ExpandAll),
			CommandID:         "ui.file-tree.expand-all",
			Verb:              "expand-all",
			Handler:           self.withRedraw(self.context().ExpandAll),
			Description:       tr.ExpandAll,
			Tooltip:           tr.ExpandAllTooltip,
			GetDisabledReason: self.require(self.isInTreeMode),
		},
		self.blameBinding(),
	}
	bindings = append(bindings, self.treeBindings()...)
	return append(bindings, self.copyBindings()...)
}

// treeBindings are the directional keys of the tree. Right and Left open and close an ignored folder
// that is closed or open; elsewhere they are those of any tree.
func (self *AllFilesController) treeBindings() []*types.Binding {
	tr := self.c.Tr
	return []*types.Binding{
		{
			CommandID:   "navigation.tree.collapse",
			Verb:        "collapse-tree-node",
			Handler:     self.navigate(false),
			Description: tr.CollapseTreeNode,
		},
		{
			CommandID:   "navigation.tree.expand",
			Verb:        "expand-tree-node",
			Handler:     self.navigate(true),
			Description: tr.ExpandTreeNode,
		},
	}
}

// navigate moves through the tree (see filetree.NavigateTreeNode), except that a closed ignored folder
// is opened by expanding it and an open one is closed by collapsing it.
func (self *AllFilesController) navigate(expand bool) func() error {
	return func() error {
		node := self.context().GetSelected()
		if node == nil {
			return nil
		}
		if self.isIgnoredFolder(node) {
			path := node.GetPath()
			if expand && !self.context().IsOpenFolder(path) {
				self.c.Helpers().AllFiles.OpenFolder(path)
				return nil
			}
			if !expand && self.context().IsOpenFolder(path) {
				self.c.Helpers().AllFiles.CloseFolder(path)
				return nil
			}
		}
		if index, changed := filetree.NavigateTreeNode(self.context(), node.Raw(), expand); changed {
			self.context().SetSelection(index)
			self.c.PostRefreshUpdate(self.context())
		}
		return nil
	}
}

// isIgnoredFolder reports whether the node is an ignored folder, open or closed.
func (self *AllFilesController) isIgnoredFolder(node *filetree.FileNode) bool {
	if node.File == nil {
		return self.context().IsOpenFolder(node.GetPath())
	}
	return node.File.ShortStatus == filetree.IgnoredStatus && node.File.DirectoryKind == models.PlainDirectory
}

// enter opens a closed ignored folder, and focuses the main view of any other entry.
func (self *AllFilesController) enter() error {
	node := self.context().GetSelected()
	if node != nil && self.isIgnoredFolder(node) && !self.context().IsOpenFolder(node.GetPath()) {
		self.c.Helpers().AllFiles.OpenFolder(node.GetPath())
		return nil
	}
	return focusMainView(self.c, self.context(), -1)
}

func (self *AllFilesController) withRedraw(change func()) func() error {
	return func() error {
		change()
		self.c.PostRefreshUpdate(self.context())
		return nil
	}
}

// collapseAll collapses every folder, and closes the ignored folders that are open, since they are
// folders too.
func (self *AllFilesController) collapseAll() error {
	self.c.Helpers().AllFiles.CollapseAll()
	return nil
}

func (self *AllFilesController) isInTreeMode() *types.DisabledReason {
	if !self.context().InTreeMode() {
		return &types.DisabledReason{Text: self.c.Tr.DisabledInFlatView}
	}
	return nil
}

func (self *AllFilesController) handleStatusFilterPressed() error {
	currentFilter := self.context().GetStatusFilter()
	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.FileStatusMenuTitle,
		Items: []*types.MenuItem{
			{
				Label:     self.c.Tr.FilterTrackedFiles,
				CommandID: "file.filter-tracked",
				Verb:      "filter",
				OnPress: func() error {
					return self.setStatusFiltering(filetree.DisplayTracked)
				},
				Keys:   menuKey('t'),
				Widget: types.MakeMenuRadioButton(currentFilter == filetree.DisplayTracked),
			},
			{
				Label:     self.c.Tr.FilterUntrackedFiles,
				CommandID: "file.filter-untracked",
				Verb:      "filter",
				OnPress: func() error {
					return self.setStatusFiltering(filetree.DisplayUntracked)
				},
				Keys:   menuKey('T'),
				Widget: types.MakeMenuRadioButton(currentFilter == filetree.DisplayUntracked),
			},
			{
				Label:     self.c.Tr.FilterIgnoredFiles,
				CommandID: "file.filter-ignored",
				Verb:      "filter",
				OnPress: func() error {
					return self.setStatusFiltering(filetree.DisplayIgnored)
				},
				Keys:   menuKey('i'),
				Widget: types.MakeMenuRadioButton(currentFilter == filetree.DisplayIgnored),
			},
			{
				Label:     self.c.Tr.NoFilter,
				CommandID: "file.clear-status-filter",
				Verb:      "clear-filter",
				OnPress: func() error {
					return self.setStatusFiltering(filetree.DisplayAll)
				},
				Keys:   menuKey('r'),
				Widget: types.MakeMenuRadioButton(currentFilter == filetree.DisplayAll),
			},
		},
	})
}

// setStatusFiltering shows the files that the filter keeps, and says which filter it is in the subtitle.
// The filter does not change Git's status, so the list is not read again.
func (self *AllFilesController) setStatusFiltering(filter filetree.FileTreeDisplayFilter) error {
	self.context().SetStatusFilterPreservingSelection(filter)
	self.c.Contexts().AllFiles.GetView().Subtitle = self.filteringLabel(filter)
	self.c.PostRefreshUpdate(self.context())
	return nil
}

func (self *AllFilesController) filteringLabel(filter filetree.FileTreeDisplayFilter) string {
	switch filter {
	case filetree.DisplayTracked:
		return self.c.Tr.FilterLabelTrackedFiles
	case filetree.DisplayUntracked:
		return self.c.Tr.FilterLabelUntrackedFiles
	case filetree.DisplayIgnored:
		return self.c.Tr.FilterLabelIgnoredFiles
	}
	return ""
}

// ignoreMenu is i: Files' menu, in which Ignore and Exclude are disabled for a row that is ignored already.
func (self *AllFilesController) ignoreMenu(node *filetree.FileNode) error {
	var alreadyIgnored *types.DisabledReason
	if self.isIgnoredRow(node) {
		alreadyIgnored = &types.DisabledReason{Text: self.c.Tr.AlreadyIgnored}
	}
	return self.files.ignoreOrExcludeMenu(self.context(), node, alreadyIgnored)
}

// isIgnoredRow reports whether the row is an ignored file or an ignored folder, open or closed.
func (self *AllFilesController) isIgnoredRow(node *filetree.FileNode) bool {
	return self.isIgnoredFolder(node) || (node.File != nil && node.File.ShortStatus == filetree.IgnoredStatus)
}

// blameBinding is v b: the blame of a tracked file, as Files has it for its tracked files.
func (self *AllFilesController) blameBinding() *types.Binding {
	return blameOpenBinding(self.c,
		self.withItem(func(node *filetree.FileNode) error {
			return openBlame(self.c, blame.Version{Kind: blame.KindWorking, Path: node.GetPath()}, 1)
		}),
		self.require(self.singleItemSelected(self.blameReason)),
	)
}

func (self *AllFilesController) blameReason(node *filetree.FileNode) *types.DisabledReason {
	if node.File == nil || self.isIgnoredFolder(node) || node.File.ShortStatus == filetree.IgnoredStatus {
		return &types.DisabledReason{Text: self.c.Tr.BlameUntrackedReason}
	}
	return workingFileBlameReason(self.c, node)
}

// edit opens the files in the editor, as Files does.
func (self *AllFilesController) edit(nodes []*filetree.FileNode) error {
	return self.c.Helpers().Files.EditFiles(lo.FilterMap(nodes,
		func(node *filetree.FileNode, _ int) (string, bool) {
			return node.GetPath(), isFileOnDisk(node)
		}))
}

func (self *AllFilesController) canEditFiles(nodes []*filetree.FileNode) *types.DisabledReason {
	if lo.NoneBy(nodes, func(node *filetree.FileNode) bool { return isFileOnDisk(node) }) {
		return &types.DisabledReason{
			Text:             self.c.Tr.ErrCannotEditDirectory,
			ShowErrorInPanel: true,
		}
	}
	return nil
}

// isFileOnDisk reports whether the row is a file. A closed ignored folder and a repository of its own
// are entries without children too, but folders.
func isFileOnDisk(node *filetree.FileNode) bool {
	return node.File != nil && node.File.DirectoryKind == models.NotADirectory
}

func (self *AllFilesController) open() error {
	node := self.context().GetSelected()
	if node == nil {
		return nil
	}
	return self.c.Helpers().Files.OpenFile(node.GetPath())
}

// Leaving the list for Files: see GetOnFocusLost.
func (self *AllFilesController) GetOnFocusLost() func(types.OnFocusLostOpts) {
	return func(opts types.OnFocusLostOpts) {
		if pane0Context(self.c, opts.NewContextKey) {
			return
		}
		node := self.context().GetSelected()
		self.c.Helpers().AllFiles.Leave()
		if opts.NewContextKey != context.FILES_CONTEXT_KEY || node == nil {
			return
		}
		// Escape returns to Files with the same path selected, if Files has it.
		files := self.c.Contexts().Files
		files.ExpandToPath(node.GetInternalPath())
		if index, found := files.GetIndexForPath(node.GetInternalPath()); found {
			files.SetSelection(index)
		}
	}
}

// pane0Context reports whether the focus moves to the main view of the list, which keeps the list shown.
func pane0Context(c *ControllerCommon, key types.ContextKey) bool {
	return slices.Contains([]types.ContextKey{
		context.NORMAL_MAIN_CONTEXT_KEY,
		context.NORMAL_SECONDARY_CONTEXT_KEY,
		context.BLAME_CONTEXT_KEY,
		context.MERGE_WORKSPACE_CONTEXT_KEY,
		context.DIFF_EDITOR_CONTEXT_KEY,
	}, key)
}

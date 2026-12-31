package controllers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Enter on a file of a folder's page (see fork_working_folder_page.go and fork_commit_files_folder.go) selects
// the file in the panel whose folder the page is: Files, or the Commit files panel. In Files it does there what Enter
// does on the file: a conflicted file is resolved, a submodule entered, another repository selected. A file's diff is
// opened on the same line, and Escape from it goes back to the folder's page at the place it was left.

// folderPanel is a panel whose tree lists the files of a folder's page: Files, or Commit files.
type folderPanel interface {
	types.IListContext
	GetIndexForPath(path string) (int, bool)
	ExpandToPath(path string)
	SetSelection(index int)
}

// folderPanelOfPage returns the panel whose folder the page shows.
func (self *MainViewController) folderPanelOfPage() folderPanel {
	if self.context.ShowsCommitFolder() {
		return self.c.Contexts().CommitFiles
	}
	return self.c.Contexts().Files
}

// selectedFolderPath returns the internal path of the folder that the panel has selected, or "" when it has none.
func selectedFolderPath(panel folderPanel) string {
	switch panel := panel.(type) {
	case *context.WorkingTreeContext:
		if node := panel.GetSelected(); node != nil {
			return node.GetInternalPath()
		}
	case *context.CommitFilesContext:
		if node := panel.GetSelected(); node != nil {
			return node.GetInternalPath()
		}
	}
	return ""
}

// folderPageReadOnlyReason says why a page of files can't change its lines: they are not staged, discarded or
// edited from it. The page of a folder of Files says how to change a file; the others say how to work with its lines.
func (self *MainViewController) folderPageReadOnlyReason() *types.DisabledReason {
	text := self.c.Tr.WorkingFolderReadOnly
	if self.context.ShowsCommitFolder() || self.context.ShowsStashEntry() {
		text = self.c.Tr.CommitViewOpenFileToWork
	}
	return &types.DisabledReason{Text: text, SilentAsSingleKey: true}
}

// enterFolderFile does what Enter does on the file of a folder's page under the cursor. The file is selected in the
// panel the folder is of, and what Enter does on it there is done. A submodule of the Commit files panel has no diff
// to open, as in a commit's page.
func (self *MainViewController) enterFolderFile(review *context.DiffReview, target *context.CommitViewTarget) error {
	panel := self.folderPanelOfPage()
	folder := selectedFolderPath(panel)
	files, inFiles := panel.(*context.WorkingTreeContext)
	var file *models.File
	if inFiles {
		file = self.modelFileAt(target.Path)
	}
	switch {
	case folder == "" || (inFiles && file == nil):
		self.c.Toast(self.c.Tr.CommitViewFileNotListed)
		return nil
	case !inFiles && target.Submodule:
		self.c.Toast(self.c.Tr.CommitViewSubmoduleNotOpened)
		return nil
	}
	if _, found := selectFileInPanel(self.c, panel, target.Path); !found {
		self.c.Toast(self.c.Tr.CommitViewFileNotListed)
		return nil
	}
	if inFiles {
		switch {
		case file.HasMergeConflicts || file.HasInlineMergeConflicts || target.Submodule:
			// Enter in Files resolves the conflict or enters the submodule, from the selected entry.
			self.c.Context().Push(files, types.OnFocusOpts{})
			return files.Inspect()
		case file.IsNestedRepository():
			self.c.Context().Push(files, types.OnFocusOpts{})
			return nil
		}
	}

	back := &context.CommitViewReturn{Parent: panel, Place: review.Place(), Jump: self.context.JumpPlace, Folder: folder}
	self.c.PostRefreshUpdate(panel)
	self.revealInFileDiff(target)
	self.c.Context().Push(panel, types.OnFocusOpts{})
	self.c.Context().Push(self.context, types.OnFocusOpts{})
	self.context.CommitViewReturn = back
	return nil
}

// returnToFolderPage shows the folder's page again, at the place it was left, after the file opened from it has been
// left with Escape. A folder that is gone sends the focus to its panel, as Escape does there.
func (self *MainViewController) returnToFolderPage(back *context.CommitViewReturn) {
	panel := back.Parent.(folderPanel)
	self.context.CommitViewReturn = nil
	index, found := panel.GetIndexForPath(back.Folder)
	if !found {
		self.c.Context().Push(panel, types.OnFocusOpts{})
		return
	}
	panel.SetSelection(index)
	self.context.RestorePlace = back.Place
	self.c.Context().Push(panel, types.OnFocusOpts{})
	self.c.Context().Push(self.context, types.OnFocusOpts{})
	self.context.JumpPlace = back.Jump
}

// modelFileAt returns the file of the model at path, or nil.
func (self *MainViewController) modelFileAt(path string) *models.File {
	return modelFileAt(self.c, path)
}

// modelFileAt returns the file of the model at path, or nil.
func modelFileAt(c *ControllerCommon, path string) *models.File {
	for _, file := range c.Model().Files {
		if file.Path == path {
			return file
		}
	}
	return nil
}

// selectFileInPanel selects the file at path in the panel, expanding the folders it is in, and reports whether the
// file is listed there.
func selectFileInPanel(c *ControllerCommon, panel folderPanel, path string) (int, bool) {
	internal := filetree.InternalTreePathForFilePath(filepath.ToSlash(path), c.UserConfig().Gui.ShowRootItemInFileTree)
	panel.ExpandToPath(internal)
	index, found := panel.GetIndexForPath(internal)
	if found {
		panel.SetSelection(index)
	}
	return index, found
}

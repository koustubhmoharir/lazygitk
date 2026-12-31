package controllers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Enter on a file of a folder's page (see fork_working_folder_page.go) selects the file in Files, and
// does there what Enter does on it: a conflicted file is resolved, a submodule entered, another repository
// selected. A file's diff is opened on the same line, and Escape from it goes back to the folder's page at
// the place it was left.

// folderPageReadOnlyReason says why the page of a folder can't change its files: its lines are not staged,
// discarded or edited from it. The file is opened with Enter for that.
func (self *MainViewController) folderPageReadOnlyReason() *types.DisabledReason {
	return &types.DisabledReason{Text: self.c.Tr.WorkingFolderReadOnly, SilentAsSingleKey: true}
}

// enterFolderFile does what Enter does on the file of a folder's page under the cursor.
func (self *MainViewController) enterFolderFile(review *context.DiffReview, target *context.CommitViewTarget) error {
	file := self.modelFileAt(target.Path)
	files := self.c.Contexts().Files
	folder := files.GetSelected()
	if file == nil || folder == nil {
		self.c.Toast(self.c.Tr.CommitViewFileNotListed)
		return nil
	}
	if _, found := selectFileInFiles(self.c, target.Path); !found {
		self.c.Toast(self.c.Tr.CommitViewFileNotListed)
		return nil
	}
	switch {
	case file.HasMergeConflicts || file.HasInlineMergeConflicts || target.Submodule:
		// Enter in Files resolves the conflict or enters the submodule, from the selected entry.
		self.c.Context().Push(files, types.OnFocusOpts{})
		return files.Inspect()
	case file.IsNestedRepository():
		self.c.Context().Push(files, types.OnFocusOpts{})
		return nil
	}

	back := &context.CommitViewReturn{Place: review.Place(), Jump: self.context.JumpPlace, Folder: folder.GetInternalPath()}
	self.c.PostRefreshUpdate(files)
	self.revealInFileDiff(target)
	self.c.Context().Push(files, types.OnFocusOpts{})
	self.c.Context().Push(self.context, types.OnFocusOpts{})
	self.context.CommitViewReturn = back
	return nil
}

// returnToFolderPage shows the folder's page again, at the place it was left, after the file opened from
// it has been left with Escape. A folder that is gone sends the focus to Files, as Escape does there.
func (self *MainViewController) returnToFolderPage(back *context.CommitViewReturn) {
	files := self.c.Contexts().Files
	self.context.CommitViewReturn = nil
	index, found := files.FileTreeViewModel.GetIndexForPath(back.Folder)
	if !found {
		self.c.Context().Push(files, types.OnFocusOpts{})
		return
	}
	files.SetSelection(index)
	self.context.RestorePlace = back.Place
	self.c.Context().Push(files, types.OnFocusOpts{})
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

// selectFileInFiles selects the file at path in Files, expanding the folders it is in, and reports
// whether the file is listed there.
func selectFileInFiles(c *ControllerCommon, path string) (int, bool) {
	files := c.Contexts().Files
	internal := filetree.InternalTreePathForFilePath(filepath.ToSlash(path), c.UserConfig().Gui.ShowRootItemInFileTree)
	files.ExpandToPath(internal)
	index, found := files.GetIndexForPath(internal)
	if found {
		files.SetSelection(index)
	}
	return index, found
}

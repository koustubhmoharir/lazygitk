package controllers

import (
	"fmt"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the flat `y` copy keys of the All files list: name, path, absolute path and the content on
// disk. The items are those of the copy menu, as the other lists have them (see fork_files_copy.go).
func (self *AllFilesController) copyBindings() []*types.Binding {
	return flatMenuItemBindings(self.copyMenuItems,
		flatMenuEntry{"clipboard.copy-file-name", self.c.Tr.CopyFileNameToClipboard},
		flatMenuEntry{"clipboard.copy-absolute-file-path", self.c.Tr.CopyAbsoluteFilePathToClipboard},
		flatMenuEntry{"clipboard.copy-file-path", self.c.Tr.CopyRelativeFilePath},
		flatMenuEntry{"clipboard.copy-history-file-content", self.c.Tr.CopyFileContentToClipboard},
	)
}

func (self *AllFilesController) copyMenuItems() []*types.MenuItem {
	node := self.context().GetSelected()
	singleItem := self.require(self.singleItemSelected())

	return []*types.MenuItem{
		{
			Label:     self.c.Tr.CopyFileName,
			CommandID: "clipboard.copy-file-name",
			Verb:      "copy",
			OnPress: func() error {
				if err := self.c.OS().CopyToClipboard(node.Name()); err != nil {
					return err
				}
				self.c.Toast(self.c.Tr.FileNameCopiedToast)
				return nil
			},
			DisabledReason: singleItem(),
			Keys:           menuKey('n'),
		},
		{
			Label:     self.c.Tr.CopyRelativeFilePath,
			CommandID: "clipboard.copy-file-path",
			Verb:      "copy",
			OnPress: func() error {
				if err := self.c.OS().CopyToClipboard(node.GetPath()); err != nil {
					return err
				}
				self.c.Toast(self.c.Tr.FilePathCopiedToast)
				return nil
			},
			DisabledReason: singleItem(),
			Keys:           menuKey('p'),
		},
		{
			Label:     self.c.Tr.CopyAbsoluteFilePath,
			CommandID: "clipboard.copy-absolute-file-path",
			Verb:      "copy",
			OnPress: func() error {
				absPath, err := filepath.Abs(node.GetPath())
				if err != nil {
					return err
				}
				if err := self.c.OS().CopyToClipboard(absPath); err != nil {
					return err
				}
				self.c.Toast(self.c.Tr.FilePathCopiedToast)
				return nil
			},
			DisabledReason: singleItem(),
			Keys:           menuKey('P'),
		},
		{
			Label:     self.c.Tr.CopyFileContent,
			CommandID: "clipboard.copy-history-file-content",
			Verb:      "copy",
			OnPress: func() error {
				if err := self.copyFileContentToClipboard(node.GetPath()); err != nil {
					return err
				}
				self.c.Toast(self.c.Tr.FileContentCopiedToast)
				return nil
			},
			DisabledReason: self.require(self.singleItemSelected(
				func(node *filetree.FileNode) *types.DisabledReason {
					if !isFileOnDisk(node) {
						return &types.DisabledReason{
							Text:             self.c.Tr.ErrCannotCopyContentOfDirectory,
							ShowErrorInPanel: true,
						}
					}
					return nil
				}))(),
			Keys: menuKey('c'),
		},
	}
}

// copyFileContentToClipboard copies what the file holds on disk, which is read in Go.
func (self *AllFilesController) copyFileContentToClipboard(path string) error {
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

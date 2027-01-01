package controllers

import "github.com/jesseduffield/lazygit/pkg/gui/filetree"

// Fork: the lists of working files, Files and All files, share their staging and ignoring commands (see
// fork_all_files_stage.go and fork_all_files_controller.go). Those commands read what the list they are
// used from filters by, which is its glob and its status filter, through this interface.
type fileList interface {
	Glob() *filetree.Glob
	IsPathFiltered() bool
	GetStatusFilter() filetree.FileTreeDisplayFilter
}

var _ fileList = (*filetree.FileTreeViewModel)(nil)

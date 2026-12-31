package context

import (
	"strings"
	"unicode"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
)

// Fork: in the full listing of a commit's files, the main view shows the content of a
// selected file, a listing of a selected folder, or the commit a selected submodule
// records, rather than a diff (item 1 of "browse a commit's files"). This file decides
// what a selection shows; the controller renders it and the commit files context
// reports to the main view whether it is a diff.

// CommitFileShow is what the main view shows for the selected entry of the commit
// files panel.
type CommitFileShow int

const (
	// CommitFileShowDiff: the commit's changes under the entry, as the changed-files
	// listing shows them. That is every entry of the changed-files listing, and the
	// full listing when nothing is selected.
	CommitFileShowDiff CommitFileShow = iota
	// CommitFileShowContent: the file's content at the commit.
	CommitFileShowContent
	// CommitFileShowDeletedContent: the file's content before the commit, for a file
	// the commit deleted.
	CommitFileShowDeletedContent
	// CommitFileShowFolder: the entries of a folder at the commit, or of the root.
	CommitFileShowFolder
	// CommitFileShowSubmodule: the commit a submodule records at the commit, and the
	// one before it when the commit changed the submodule.
	CommitFileShowSubmodule
	// CommitFileShowBuiltinDiff: a changed file of the changed-files listing, shown as its
	// inline diff in the built-in view. It is a diff of the file, so the patch can be built
	// from it as from any diff (see ShowsBuiltinDiff). The full listing never shows it.
	CommitFileShowBuiltinDiff
)

// CommitFileShowFor decides what the main view shows for the selected node. node is nil
// when nothing is selected. hasParent says whether the commit has a parent to show a
// deleted file from; without one there is nothing before the commit, so the entry shows
// its diff.
func CommitFileShowFor(fullListing bool, node *filetree.CommitFileNode, hasParent bool) CommitFileShow {
	if !fullListing || node == nil {
		return CommitFileShowDiff
	}
	if !node.IsFile() {
		return CommitFileShowFolder
	}
	file := node.File
	if file.Submodule {
		return CommitFileShowSubmodule
	}
	if file.Deleted() {
		if hasParent {
			return CommitFileShowDeletedContent
		}
		return CommitFileShowDiff
	}
	return CommitFileShowContent
}

// Show is what the main view shows for the selection, which is CommitFileShowDiff for
// the changed-files listing and when nothing is selected.
func (self *CommitFilesContext) Show() CommitFileShow {
	if self.GetRef() == nil {
		return CommitFileShowDiff
	}
	if self.showsBuiltinDiff(self.GetSelected()) {
		return CommitFileShowBuiltinDiff
	}
	from, _ := self.GetFromAndToForDiff()
	return CommitFileShowFor(self.IsFullListing(), self.GetSelected(), CommitFileHasParent(from))
}

// ShowsFileContent reports whether the selection is shown as file content rather than as
// a diff.
func (self *CommitFilesContext) ShowsFileContent() bool {
	show := self.Show()
	return show == CommitFileShowContent || show == CommitFileShowDeletedContent
}

// ShowsNoDiff reports whether the main view shows something other than a diff of the
// selection: file content, a folder listing or a submodule.
func (self *CommitFilesContext) ShowsNoDiff() bool {
	show := self.Show()
	return show != CommitFileShowDiff && show != CommitFileShowBuiltinDiff
}

// ShowsBuiltinDiff reports whether the main view shows the selection in the built-in view.
func (self *CommitFilesContext) ShowsBuiltinDiff() bool {
	return self.Show() == CommitFileShowBuiltinDiff
}

// ShowsBuiltinFolderPage reports whether the built-in view shows the selected folder of the listing as a
// page of its files (see controllers/fork_commit_files_folder.go). A comparison's files are shown in the
// built-in view whichever renderer is chosen, as its files are, and a merge review has no folders. The full
// listing shows a folder's listing instead.
func (self *CommitFilesContext) ShowsBuiltinFolderPage() bool {
	node := self.GetSelected()
	if node == nil || node.IsFile() || self.IsFullListing() {
		return false
	}
	if self.Comparison != nil {
		return self.Comparison.Merge == nil
	}
	return self.builtinDiffSelected()
}

// showsBuiltinDiff reports whether the built-in view shows node, the selection, as a diff. It
// is when the built-in view is the current renderer and node is one file of the changed-files
// listing, which holds only files the commit changed. The full listing shows the content of
// every file, changed or not, whichever renderer is current, so it is never the built-in view.
// A submodule is not a file the view can show, and neither is a path with control characters,
// which would break the rows' records (see types.FileDiffTask).
func (self *CommitFilesContext) showsBuiltinDiff(node *filetree.CommitFileNode) bool {
	if node == nil || !node.IsFile() || self.IsFullListing() || (self.Comparison == nil && !self.builtinDiffSelected()) {
		return false
	}
	file := node.File
	return !file.Submodule && !hasControlCharacter(file.Path) && !hasControlCharacter(file.PreviousPath)
}

// hasControlCharacter reports whether s has a control character in it.
func hasControlCharacter(s string) bool {
	return strings.ContainsFunc(s, unicode.IsControl)
}

// CommitFileHasParent reports whether the parent named by from is a commit, rather than
// the empty tree that a root commit's parent is.
func CommitFileHasParent(from string) bool {
	return from != "" && from != models.EmptyTreeCommitHash
}

package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// Fork: the built-in view shows a working file as one of three comparisons, chosen by tabs in
// the main view (see controllers/fork_working_file_diff.go). The choice is kept here, for the
// session, so that moving from file to file keeps it.

// Comparison is the comparison the built-in view shows for a working file.
func (self *WorkingTreeContext) Comparison() git_commands.WorkingFileComparison {
	return self.comparison
}

// NextComparison shows the next comparison of the selected file in the built-in view, and renders
// it. It is what Tab does in the main view, and t n d in Files.
func (self *WorkingTreeContext) NextComparison() {
	self.comparison = self.comparison.Next()
	self.HandleRenderToMain()
}

// PreviousComparison shows the comparison before the current one, and renders it. It is what
// Shift+Tab does in the main view.
func (self *WorkingTreeContext) PreviousComparison() {
	self.comparison = self.comparison.Previous()
	self.HandleRenderToMain()
}

// ShowComparison shows the given comparison of the selected file in the built-in view, and renders it.
func (self *WorkingTreeContext) ShowComparison(comparison git_commands.WorkingFileComparison) {
	self.comparison = comparison
	self.HandleRenderToMain()
}

// ShowsBuiltinDiff reports whether the built-in view shows the selected entry as a working
// file's comparison. It is when the built-in view is the current renderer and the selection is
// one file that the view can compare: not a folder, a submodule, a conflicted file, or a path
// with control characters, which would break the rows' records (see types.FileDiffTask).
func (self *WorkingTreeContext) ShowsBuiltinDiff() bool {
	node := self.GetSelected()
	if node == nil || node.File == nil || !self.builtinDiffSelected() {
		return false
	}
	file := node.File
	if file.DirectoryKind != models.NotADirectory || file.HasMergeConflicts || file.HasInlineMergeConflicts {
		return false
	}
	if self.isSubmodule(file.Path) {
		return false
	}
	return !hasControlCharacter(file.Path) && !hasControlCharacter(file.PreviousPath)
}

// isSubmodule reports whether the repository has a submodule at path, which git's status lists
// as a file of its own.
func (self *WorkingTreeContext) isSubmodule(path string) bool {
	for _, submodule := range self.c.Model().Submodules {
		if submodule.Path == path {
			return true
		}
	}
	return false
}

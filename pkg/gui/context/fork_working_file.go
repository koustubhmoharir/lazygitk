package context

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the built-in view shows a working file as one of three comparisons, chosen by tabs in
// the main view (see controllers/fork_working_file_diff.go). The choice is kept here, for the
// session, so that moving from file to file keeps it.

// Comparison is the comparison the built-in view shows for a working file.
func (self *WorkingTreeContext) Comparison() git_commands.WorkingFileComparison {
	return self.comparison
}

// NextComparison shows the next comparison of the selected file in the built-in view, and renders
// it. It is what Ctrl+PageDown does in the main view, and t n d in Files. Unsaved edits are asked about first.
func (self *WorkingTreeContext) NextComparison() {
	self.GuardLeaving(func() {
		self.comparison = self.comparison.Next()
		self.HandleRenderToMain()
	})
}

// PreviousComparison shows the comparison before the current one, and renders it. It is what
// Ctrl+PageUp does in the main view. Unsaved edits are asked about first.
func (self *WorkingTreeContext) PreviousComparison() {
	self.GuardLeaving(func() {
		self.comparison = self.comparison.Previous()
		self.HandleRenderToMain()
	})
}

// ShowComparison shows the given comparison of the selected file in the built-in view, and renders
// it. Unsaved edits are asked about first.
func (self *WorkingTreeContext) ShowComparison(comparison git_commands.WorkingFileComparison) {
	self.GuardLeaving(func() {
		self.comparison = comparison
		self.HandleRenderToMain()
	})
}

// SetLeaveGuard sets how the editing of the working file is asked about before it is left: the
// controllers set it, as the question needs them (see controllers/fork_working_file_edit.go).
func (self *WorkingTreeContext) SetLeaveGuard(guard func(focus types.Context, then func())) {
	self.leaveGuard = guard
}

// GuardLeaving runs then once the unsaved edits of the working file are dealt with: at once when
// there are none, and otherwise when the user has chosen to save or discard them. Cancel runs nothing.
// It is called before the file or its comparison is left, while the focused view is the
// one being left.
func (self *WorkingTreeContext) GuardLeaving(then func()) {
	self.GuardLeavingFrom(nil, then)
}

// GuardLeavingFrom is GuardLeaving for a view that has already lost the focus: focus is the view being
// left, which a Cancel gives the focus back to. A nil focus is the focused view.
func (self *WorkingTreeContext) GuardLeavingFrom(focus types.Context, then func()) {
	if self.leaveGuard == nil {
		then()
		return
	}
	self.leaveGuard(focus, then)
}

// ShowComparisonLeaving shows the comparison of the selected file after the unsaved edits are dealt with,
// with then called first, so that the caller can move the focus to the main view it shows it in.
func (self *WorkingTreeContext) ShowComparisonLeaving(comparison git_commands.WorkingFileComparison, then func()) {
	self.GuardLeaving(func() {
		self.comparison = comparison
		then()
		self.HandleRenderToMain()
	})
}

// ShowsBuiltinDiff reports whether the built-in view shows the selected entry as a working
// file's comparison. It is when the built-in view is shown and the selection is
// one file that the view can compare: not a folder, a submodule, a conflicted file, or a path
// with control characters, which would break the rows' records (see types.FileDiffTask).
func (self *WorkingTreeContext) ShowsBuiltinDiff() bool {
	node := self.GetSelected()
	if node == nil || node.File == nil || !self.ListContextTrait.c.State().ShowsBuiltinDiffView() {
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

// ShowsBuiltinFolderPage reports whether the built-in view shows the selected entry as a folder's page of
// its files (see controllers/fork_working_folder_page.go). It is asked apart from ShowsBuiltinDiff, which
// is about one file.
func (self *WorkingTreeContext) ShowsBuiltinFolderPage() bool {
	node := self.GetSelected()
	return node != nil && node.File == nil && self.ListContextTrait.c.State().ShowsBuiltinDiffView()
}

// SetInspect sets what Enter does on the selected entry of Files, which a file of a folder's page uses
// after it selects the entry (see controllers/fork_working_folder_open.go).
func (self *WorkingTreeContext) SetInspect(inspect func() error) {
	self.inspect = inspect
}

// Inspect does what Enter does on the selected entry.
func (self *WorkingTreeContext) Inspect() error {
	return self.inspect()
}

// EditSession returns the editing of the working file the built-in view shows, or nil when no
// working file's comparison has been shown yet.
func (self *WorkingTreeContext) EditSession() *filediff.EditSession {
	return self.edit
}

// SetEditSession makes s the editing of the working file the built-in view shows; nil ends it.
func (self *WorkingTreeContext) SetEditSession(s *filediff.EditSession) {
	self.edit = s
}

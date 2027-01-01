package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Files offers the built-in diff and blame under v. A conflicted
// entry adds resolution, a submodule adds entry. External merge is under e.
//
// These routes have their own command IDs so that the menu can omit the ones
// that do not apply. Their handlers are shared with the routes they mirror, and
// the mirrored routes keep their own keys everywhere.

func (self *FilesController) inspectMenuBindings() []*types.Binding {
	return []*types.Binding{
		// Fork: v b blames the file, in the blame view (fork_blame_open.go).
		self.blameWorkingFileEntry(),
		// Fork: v i says why the file is ignored, as All files has it too (fork_ignore_explain.go).
		explainIgnoreBinding(self.c,
			self.withItem(func(node *filetree.FileNode) error { return explainIgnore(self.c, node) }),
			self.require(self.singleItemSelected())),
		{
			CommandID: "file.inspect.resolve", Verb: "resolve",
			Handler:           self.withItem(self.resolveConflictEntry),
			GetDisabledReason: self.require(self.singleItemSelected(self.inspectResolveDisabledReason)),
			Description:       self.c.Tr.InspectResolveConflict,
		},
		{
			CommandID: "file.inspect.submodule", Verb: "enter-submodule",
			Handler:           self.withItem(self.enterSubmoduleEntry),
			GetDisabledReason: self.require(self.singleItemSelected(self.inspectSubmoduleDisabledReason)),
			Description:       self.c.Tr.InspectEnterSubmodule,
		},
		{
			CommandID: "file.inspect.diff", Verb: "focus-diff",
			Handler:           self.withItem(self.focusDiffForEntry),
			GetDisabledReason: self.require(self.singleItemSelected(self.inspectDiffDisabledReason)),
			Description:       self.c.Tr.InspectShowDiff,
		},
	}
}

// inspectResolveDisabledReason applies to a conflicted file, the same test that
// Enter's resolution uses. Directories and unconflicted files have no route.
func (self *FilesController) inspectResolveDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	if node.File == nil || !node.File.HasMergeConflicts {
		return self.inspectNotApplicable()
	}
	return nil
}

// inspectSubmoduleDisabledReason applies to a submodule entry that Enter enters.
// A conflicted submodule is resolved by Enter instead, so it is excluded.
func (self *FilesController) inspectSubmoduleDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	if node.File == nil || node.File.HasMergeConflicts || !self.isSubmoduleEntry(node.File) {
		return self.inspectNotApplicable()
	}
	return nil
}

// inspectDiffDisabledReason applies to every file: the v menu shows its diff, as Enter does. A
// directory has no file to show.
func (self *FilesController) inspectDiffDisabledReason(node *filetree.FileNode) *types.DisabledReason {
	if node.File == nil {
		return self.inspectNotApplicable()
	}
	return nil
}

// inspectNotApplicable is inapplicable, so the v menu omits the route and a
// prefix with no applicable route does nothing at all.
func (self *FilesController) inspectNotApplicable() *types.DisabledReason {
	return &types.DisabledReason{Text: self.c.Tr.InspectNotApplicable, Inapplicable: true}
}

func (self *FilesController) resolveConflictEntry(node *filetree.FileNode) error {
	if node.File == nil {
		return nil
	}
	return self.resolveConflictedFile(node.File)
}

func (self *FilesController) enterSubmoduleEntry(node *filetree.FileNode) error {
	if node.File == nil {
		return nil
	}
	return self.enterSubmodule(node.File)
}

// focusDiffForEntry is the focus-only route of 0, which only shows the diff.
func (self *FilesController) focusDiffForEntry(*filetree.FileNode) error {
	return focusMainView(self.c, self.context(), -1)
}

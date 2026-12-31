package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// WorkingTreeDiffActions implements what the files panel offers on the diff it renders
// into the focused main view. Git's diff of the working tree is read-only: its lines are
// not staged, unstaged or discarded. What it does offer is x in the built-in comparison of
// a working file, which takes the other side's lines (fork_working_file_edit.go).
type WorkingTreeDiffActions struct {
	c *ControllerCommon
}

var _ types.FocusedMainViewDiscardActions = &WorkingTreeDiffActions{}

func NewWorkingTreeDiffActions(c *ControllerCommon) *WorkingTreeDiffActions {
	return &WorkingTreeDiffActions{c: c}
}

func (self *WorkingTreeDiffActions) context() *context.WorkingTreeContext {
	return self.c.Contexts().Files
}

// PlainDiff hands out the working tree's diff for the given files, taken from the
// side of the index that the asking pane shows.
func (self *WorkingTreeDiffActions) PlainDiff(pane types.DiffPaneContext, paths []string) string {
	// Fork: a folder's page copies the diff of the comparison of each of the files it copies (see folderPageDiff).
	if main, ok := pane.(*context.MainContext); ok && main.ShowsWorkingFolder() {
		return self.folderPageDiff(paths)
	}
	node := self.context().GetSelected()
	if node == nil {
		return ""
	}
	// Fork: the built-in view shows a comparison, which the pane doesn't tell apart, so the copy
	// is of the comparison the view shows (fork_working_file_diff.go).
	cmdObj := self.c.Git().WorkingTree.WorktreeFileDiffCmdObj(node, git_commands.DiffModePlain, self.showsStagedSide(pane), paths)
	if showsWorkingFileIn(self.c, pane) {
		cmdObj = self.c.Git().WorkingTree.ComparisonDiffCmdObj(node, self.context().Comparison(), headIsUnborn(self.c), git_commands.DiffModePlain, paths)
	}
	// An error means there is no diff to be had, which for our purposes is the same as
	// an empty one.
	diff, _ := cmdObj.RunWithOutput()
	return diff
}

// showsStagedSide reports whether the given main pane is the one showing the staged
// side of a file's diff, which is always the lower one.
func (self *WorkingTreeDiffActions) showsStagedSide(pane types.DiffPaneContext) bool {
	return pane.GetKey() == self.c.Contexts().NormalSecondary.GetKey()
}

// DiscardSelection takes the selected lines of a working file's built-in comparison: x takes
// the other side's lines instead, as an unsaved edit. The main view offers the key only where
// that view shows, so there is nothing else to do here.
func (self *WorkingTreeDiffActions) DiscardSelection(pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int) error {
	return newWorkingFileEditor(self.c).takeLines(pane, firstBufferLine, lastBufferLine)
}

// DiscardSelectionDisabledReason is nil, except over a working file's built-in comparison, where x
// takes lines and needs rows that can be edited.
func (self *WorkingTreeDiffActions) DiscardSelectionDisabledReason(pane types.DiffPaneContext) *types.DisabledReason {
	if !showsWorkingFileIn(self.c, pane) {
		return nil
	}
	if newWorkingFileEditor(self.c).unavailableIn(pane) {
		return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
	}
	return nil
}

// BlameSides says which two versions the selected file's diff in the given pane compares, for a row
// of it in path. The built-in view shows the comparison the panel is set to; the other renderers show
// the unstaged diff, index to working file, in the upper pane and the staged diff, HEAD to index, in the
// lower one. A row of another file, or a file that is not selected, has no sides here.
func (self *WorkingTreeDiffActions) BlameSides(pane types.DiffPaneContext, path string, _ bool) (types.FileRevision, types.FileRevision, bool) {
	node := self.context().GetSelected()
	if node == nil || node.File == nil || node.File.Path != path {
		return types.FileRevision{}, types.FileRevision{}, false
	}
	if showsWorkingFileIn(self.c, pane) {
		oldSide, newSide, _ := workingFileSides(node.File, self.context().Comparison(), headIsUnborn(self.c))
		return oldSide, newSide, true
	}
	if self.showsStagedSide(pane) {
		return types.FileRevision{Source: types.FileInHead, Path: path}, types.FileRevision{Source: types.FileInIndex, Path: path}, true
	}
	return types.FileRevision{Source: types.FileInIndex, Path: path}, types.FileRevision{Source: types.FileInWorkingTree, Path: path}, true
}

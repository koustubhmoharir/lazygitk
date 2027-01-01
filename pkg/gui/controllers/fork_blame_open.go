package controllers

import (
	"errors"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/gui/blame"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: the routes into the blame view, all of them v b (see blameOpenBinding): on a file in Files,
// on a file that a commit changed or holds (Commit files), and on a line of the focused diff. Each
// route says which version of the file the blame is of, and the line that is selected in it.

// blameOpenCommandID is the command of v b, which opens the blame in every pane that can open one. In
// the blame view itself it blames the version before the line's commit instead.
const blameOpenCommandID = "blame.open"

// blameOpenBinding is v b in a pane. The handler opens the blame of the pane's selection.
func blameOpenBinding(c *ControllerCommon, handler func() error, disabled func() *types.DisabledReason) *types.Binding {
	return &types.Binding{
		CommandID:         blameOpenCommandID,
		Verb:              "blame",
		Handler:           handler,
		GetDisabledReason: disabled,
		Description:       c.Tr.BlameFile,
	}
}

// openBlame opens the blame of a version, from the pane the focus is in. The unsaved edits of the
// built-in view are asked about first, since the blame takes the focus from the view that holds them.
func openBlame(c *ControllerCommon, version blame.Version, line int) error {
	// A version names its commit by a revision, such as a commit's parent, which the blame resolves to the
	// full hash that its title and its later revisions use.
	if version.Kind == blame.KindCommit {
		hash, err := c.Git().Blame.ResolveCommit(version.Commit)
		if err != nil {
			return err
		}
		version.Commit = hash
	}
	open := func() {
		c.Helpers().Blame.Open(version, line)
	}
	if session := c.Contexts().Files.EditSession(); session != nil && session.AnyModified() {
		c.Contexts().Files.GuardLeaving(open)
		return nil
	}
	open()
	return nil
}

// workingFileBlameReason says why the blame of a working file is crossed out, if it is.
// Fork: it is shared with the All files list, whose tracked files are blamed the same way.
func workingFileBlameReason(c *ControllerCommon, node *filetree.FileNode) *types.DisabledReason {
	file := node.File
	switch {
	case file == nil:
		return (&FilesController{c: c}).inspectNotApplicable()
	case file.IsSubmodule(c.Model().Submodules):
		return &types.DisabledReason{Text: c.Tr.BlameSubmoduleReason}
	case file.HasMergeConflicts || file.HasInlineMergeConflicts:
		return &types.DisabledReason{Text: c.Tr.BlameConflictedReason}
	case headIsUnborn(c):
		return &types.DisabledReason{Text: c.Tr.BlameNoCommitsReason}
	// A file that is staged but has no commit yet is blamed: git blames its lines as not committed.
	case !file.Tracked && !file.HasStagedChanges:
		return &types.DisabledReason{Text: c.Tr.BlameUntrackedReason}
	}
	return nil
}

// blameWorkingFileEntry is v b on the selected file of Files.
func (self *FilesController) blameWorkingFileEntry() *types.Binding {
	return blameOpenBinding(self.c,
		self.withItem(func(node *filetree.FileNode) error {
			return openBlame(self.c, blame.Version{Kind: blame.KindWorking, Path: node.File.Path}, 1)
		}),
		self.require(self.singleItemSelected(func(node *filetree.FileNode) *types.DisabledReason {
			return workingFileBlameReason(self.c, node)
		})),
	)
}

// blameCommitFileBinding is v b in Commit files: the file as the commit has it, or, for a file the
// commit deleted, the version before the commit.
func (self *CommitFilesController) blameCommitFileBinding() *types.Binding {
	return blameOpenBinding(self.c,
		self.withItem(func(node *filetree.CommitFileNode) error {
			return openBlame(self.c, self.commitFileVersion(node), 1)
		}),
		self.require(self.singleItemSelected(self.commitFileBlameReason)),
	)
}

// commitFileVersion returns the version of a commit's file that the blame is of.
func (self *CommitFilesController) commitFileVersion(node *filetree.CommitFileNode) blame.Version {
	from, to := self.context().GetFromAndToForDiff()
	if r := self.context().Comparison; r != nil && r.Right == "" && node.File != nil {
		if !node.File.Deleted() {
			return blame.Version{Kind: blame.KindWorking, Path: node.File.Path}
		}
		if r.Left == git_commands.ComparisonIndex {
			return blame.Version{Kind: blame.KindStaged, Path: node.File.Path}
		}
	}
	rev := to
	if node.File != nil && node.File.ChangeStatus == "D" {
		rev = from
	}
	return blame.Version{Kind: blame.KindCommit, Commit: rev, Path: node.GetPath()}
}

// commitFileBlameReason says why the blame of a commit's file is crossed out, if it is: a folder has
// no version, and a submodule is a commit, not a file.
func (self *CommitFilesController) commitFileBlameReason(node *filetree.CommitFileNode) *types.DisabledReason {
	if node.File == nil {
		return &types.DisabledReason{Text: self.c.Tr.InspectNotApplicable, Inapplicable: true}
	}
	if node.File.Submodule {
		return &types.DisabledReason{Text: self.c.Tr.BlameSubmoduleReason}
	}
	return nil
}

// blameDiffRowBinding is v b in the focused diff of a file. The blame is of the version the selected
// row shows (see diffRowVersion).
func (self *BlameDiffController) blameDiffRowBinding() *types.Binding {
	return blameOpenBinding(self.c, self.openFromDiffRow, self.diffRowBlameReason)
}

// BlameDiffController holds the route from the focused diff into the blame view.
type BlameDiffController struct {
	baseController
	c    *ControllerCommon
	pane types.DiffPaneContext
}

var _ types.IController = &BlameDiffController{}

// NewBlameDiffController returns the controller for one of the two panes that show diffs.
func NewBlameDiffController(c *ControllerCommon, pane types.DiffPaneContext) *BlameDiffController {
	return &BlameDiffController{baseController: baseController{}, c: c, pane: pane}
}

func (self *BlameDiffController) GetKeybindings(types.KeybindingsOpts) []*types.Binding {
	return []*types.Binding{self.blameDiffRowBinding()}
}

func (self *BlameDiffController) Context() types.Context {
	return self.pane
}

// openFromDiffRow opens the blame of the selected row of the focused diff.
func (self *BlameDiffController) openFromDiffRow() error {
	version, line, reason := self.diffRowVersion()
	if reason != nil {
		return errors.New(reason.Text)
	}
	return openBlame(self.c, version, line)
}

// diffRowBlameReason says why the focused diff has no blame for its selected row.
func (self *BlameDiffController) diffRowBlameReason() *types.DisabledReason {
	_, _, reason := self.diffRowVersion()
	return reason
}

// diffRowVersion returns the version that the selected row of the focused diff shows, and the line of
// it: the new side's line, or the old side's for a removed line. The sides are what the panel beneath the
// focused main view says its diff compares, whatever shows the diff. It says why there is none.
func (self *BlameDiffController) diffRowVersion() (blame.Version, int, *types.DisabledReason) {
	view := self.pane.GetView()
	first, _, ok := view.SelectedBufferLineRange()
	if !ok {
		return blame.Version{}, 0, &types.DisabledReason{Text: self.c.Tr.BlameNoRowReason}
	}
	var info *types.DiffLineInfo
	for _, candidate := range self.c.Helpers().DiffLine.DiffLinesInBufferRange(view, first, first) {
		if candidate.IsContent() {
			info = &candidate
			break
		}
	}
	if info == nil {
		return blame.Version{}, 0, &types.DisabledReason{Text: self.c.Tr.BlameNoRowReason}
	}
	// A row's path is absolute, as the diff line helper gives it; the sides of the diff are repo-relative.
	relPath, err := filepath.Rel(self.c.Git().RepoPaths.WorktreePath(), info.Path)
	if err != nil {
		return blame.Version{}, 0, &types.DisabledReason{Text: self.c.Tr.BlameNoSidesReason}
	}
	oldSide, newSide, ok := self.diffSides(filepath.ToSlash(relPath), info.Type == types.DiffLineDeleted)
	if !ok {
		return blame.Version{}, 0, &types.DisabledReason{Text: self.c.Tr.BlameNoSidesReason}
	}
	version, line, ok := blameOfDiffRow(*info, oldSide, newSide, headHash(self.c))
	if !ok {
		return blame.Version{}, 0, &types.DisabledReason{Text: self.c.Tr.BlameNoVersionReason}
	}
	return version, line, nil
}

// diffSides returns the two versions that the diff in the pane compares for a row of it in path, as the
// panel beneath the pane says. It is false when there is no panel beneath, or it has no sides for the path.
func (self *BlameDiffController) diffSides(path string, removed bool) (types.FileRevision, types.FileRevision, bool) {
	beneath := self.c.Context().NextInStack(self.pane)
	if beneath == nil {
		return types.FileRevision{}, types.FileRevision{}, false
	}
	sides, ok := beneath.GetFocusedMainViewDiffSource().(types.FocusedMainViewBlameSource)
	if !ok {
		return types.FileRevision{}, types.FileRevision{}, false
	}
	return sides.BlameSides(self.pane, path, removed)
}

// blameOfDiffRow returns the version and the line that a blame of a row of a diff takes: the new side's
// line of a row that shows it, or the old side's line of a removed one. The sides are the two versions
// the diff compares, and head is HEAD's commit, which the committed side of a working file is.
func blameOfDiffRow(info types.DiffLineInfo, oldSide types.FileRevision, newSide types.FileRevision, head string) (blame.Version, int, bool) {
	side, line := blame.LineOfRow(info.Type == types.DiffLineDeleted, info.OldLine, info.NewLine)
	revision := newSide
	if side == blame.SideOld {
		revision = oldSide
	}
	version, ok := blameVersionOf(revision, head)
	return version, line, ok
}

// blameVersionOf returns the version a blame of a side of a diff is of. A side that holds no file, such
// as the committed side of a file that is new, has none, and so does a committed side while HEAD has
// no commit.
func blameVersionOf(side types.FileRevision, head string) (blame.Version, bool) {
	switch side.Source {
	case types.FileInWorkingTree:
		return blame.Version{Kind: blame.KindWorking, Path: side.Path}, true
	case types.FileInIndex:
		return blame.Version{Kind: blame.KindStaged, Path: side.Path}, true
	case types.FileInHead:
		return blame.Version{Kind: blame.KindCommit, Commit: head, Path: side.Path}, head != ""
	case types.FileInCommit:
		return blame.Version{Kind: blame.KindCommit, Commit: side.Rev, Path: side.Path}, true
	case types.FileAbsent:
		return blame.Version{}, false
	}
	return blame.Version{}, false
}

// headHash returns the commit that the checked-out branch points at, or "" when there is none yet.
func headHash(c *ControllerCommon) string {
	for _, branch := range c.Model().Branches {
		if branch.Head {
			// A detached HEAD has no hash in the branch, so git gives the commit it is at.
			if branch.DetachedHead {
				hash, err := c.Git().Blame.ResolveCommit("HEAD")
				if err != nil {
					return ""
				}
				return hash
			}
			return branch.CommitHash
		}
	}
	return ""
}

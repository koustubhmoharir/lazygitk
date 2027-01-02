package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// CommitDiffActions implements what a panel showing a commit's diff offers on that diff
// in the focused main view. Five panels do: the commit files panel shows the diff of one
// file of a commit, and the commits, sub-commits, stash and reflog panels the whole diff
// of whatever they have selected. They all offer the same thing and differ only in which
// diff they show, so they share this, each saying which diff that is.
type CommitDiffActions struct {
	c *ControllerCommon

	// The panel this belongs to, and what it is showing the diff of — nil when it has
	// nothing selected, and so no diff.
	panel  types.Context
	target func() *commitDiffTarget
}

// commitDiffTarget is the diff a panel is showing: the two ends of it.
type commitDiffTarget struct {
	from string
	to   string
}

var _ types.FocusedMainViewDiscardActions = &CommitDiffActions{}

func NewCommitDiffActions(
	c *ControllerCommon, panel types.Context, target func() *commitDiffTarget,
) *CommitDiffActions {
	return &CommitDiffActions{c: c, panel: panel, target: target}
}

// Only Commit files can host an explicit comparison. Its rows belong to it even when another
// pane has a local commit selected.
func (self *CommitDiffActions) comparison() *context.Comparison {
	if ctx, ok := self.panel.(*context.CommitFilesContext); ok && ctx != nil {
		return ctx.Comparison
	}
	return nil
}

// PlainDiff hands out the diff the asking pane is showing, for the given files — the
// commit's diff as in the main view, only without the commit's message and stat above it.
func (self *CommitDiffActions) PlainDiff(pane types.DiffPaneContext, paths []string) string {
	if r := self.comparison(); r != nil {
		out, err := self.c.Git().WorkingTree.RevisionDiff(r.RevisionComparison, paths, git_commands.DiffModePlain).RunForStdout()
		if err != nil {
			self.c.ErrorToast(err.Error())
		}
		return out
	}
	target := self.target()
	if target == nil {
		return ""
	}
	diff := self.c.Helpers().Diff.PlainDiffBetweenRefs(target.from, target.to, paths)
	if self.panel.GetKey() == context.STASH_CONTEXT_KEY {
		// Fork: a stash's page has its untracked files too, which are in its third parent if it has any.
		if untracked, err := self.c.Git().Commit.ResolveRefCommitHash(target.to + "^3"); err == nil {
			diff += self.c.Helpers().Diff.PlainDiffBetweenRefs(models.EmptyTreeCommitHash, untracked, paths)
		}
	}
	return diff
}

// DiscardSelection takes the selected lines of a revision comparison's working file, which
// x does in the comparison's built-in view. Taking lines out of a commit's diff is not offered,
// since that would rewrite the commit.
func (self *CommitDiffActions) DiscardSelection(pane types.DiffPaneContext, firstBufferLine int, lastBufferLine int) error {
	if r := self.comparison(); r != nil {
		if r.Right != "" {
			return nil
		}
		return newWorkingFileEditor(self.c).takeLines(pane, firstBufferLine, lastBufferLine)
	}
	return nil
}

// DiscardSelectionDisabledReason says why the selected lines can't be taken out of the
// comparison: only a working file's comparison takes them, and only in its built-in view.
// Over a commit's diff nothing is offered, so there is no reason to give.
func (self *CommitDiffActions) DiscardSelectionDisabledReason(pane types.DiffPaneContext) *types.DisabledReason {
	if r := self.comparison(); r != nil {
		if r.Right != "" || !showsWorkingFileIn(self.c, pane) || newWorkingFileEditor(self.c).unavailableIn(pane) {
			return &types.DisabledReason{Text: self.c.Tr.WorkingEditUnavailable}
		}
		return nil
	}
	return nil
}

// BlameSides says which two versions of a file the commit's diff compares, for a row of it in path: the
// commit's file before and after, in any renderer. A diff of a commit range is the same pair of trees
// the main view shows.
func (self *CommitDiffActions) BlameSides(pane types.DiffPaneContext, path string, removed bool) (types.FileRevision, types.FileRevision, bool) {
	// Fork: the actual compared revisions own the two blame targets.
	if ctx := self.c.Contexts().CommitFiles; self.panel == ctx && ctx.Comparison != nil && ctx.GetSelectedFile() != nil {
		old, newSide := comparisonSides(ctx.Comparison, ctx.GetSelectedFile())
		return old, newSide, true
	}
	target := self.target()
	if target == nil {
		return types.FileRevision{}, types.FileRevision{}, false
	}
	from := target.from
	oldPath := path
	// A file the diff renamed is compared with its old path. Only a removed line is blamed
	// under its old path, and the lookup compares the whole commit, so it is left out for
	// the other rows.
	if removed {
		previous, err := self.c.Git().Diff.PreviousPathOfRange(from, target.to, path)
		if err == nil && previous != "" {
			oldPath = previous
		}
	}
	oldSide := types.FileRevision{Source: types.FileInCommit, Rev: from, Path: oldPath}
	newSide := types.FileRevision{Source: types.FileInCommit, Rev: target.to, Path: path}
	return oldSide, newSide, true
}

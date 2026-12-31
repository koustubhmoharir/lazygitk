package controllers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: Enter in a commit's page (see gui/fork_commit_view_review.go) goes from the file list to a
// file's diff, or opens a file of the page among the commit's files, with the diff focused on the
// same line. Escape there returns to the page where it was left.

// commitViewPageReview returns the pane's review when it is a commit page's.
func (self *MainViewController) commitViewPageReview() *context.DiffReview {
	if review := self.context.Review; review != nil && review.Target != nil {
		return review
	}
	return nil
}

// enterCommitView does what Enter does on the row of the page under the cursor, which may be
// nothing.
func (self *MainViewController) enterCommitView(review *context.DiffReview) error {
	target := review.Target()
	switch {
	case target == nil:
	case target.ListPath != "":
		self.c.Helpers().DiffLine.JumpToFileInCommitView(self.context, target.ListPath)
	case self.context.ShowsFolderPage():
		return self.enterFolderFile(review, target)
	case target.Submodule:
		self.c.Toast(self.c.Tr.CommitViewSubmoduleNotOpened)
	default:
		self.openCommitViewFile(review, target)
	}
	return nil
}

// openCommitViewFile lists the files of the page's commit, or range, with the file selected, and
// focuses its diff.
func (self *MainViewController) openCommitViewFile(review *context.DiffReview, target *context.CommitViewTarget) {
	// Fork: a stash's untracked files are not among the stash's files, which the commit files list.
	if target.Untracked {
		self.c.Toast(self.c.Tr.StashUntrackedNotListed)
		return
	}
	side := self.c.Context().CurrentSide()
	panel, ok := side.(CanSwitchToDiffFiles)
	if !ok {
		return
	}
	ref, refRange := panel.GetSelectedRef(), panel.GetSelectedRefRangeForDiffFiles()
	if ref == nil {
		return
	}
	back := &context.CommitViewReturn{Parent: side, Place: review.Place(), Jump: self.context.JumpPlace}

	commitFiles := self.c.Contexts().CommitFiles
	commitFiles.PutGlobBack()
	commitFiles.Enter(context.CommitFilesEntry{
		Ref:         ref,
		RefRange:    refRange,
		CanRebase:   canRebaseDiffFiles(self.c, panel, ref, refRange),
		Parent:      side,
		WindowName:  side.GetWindowName(),
		TitlePrefix: side.GetView().TitlePrefix,
	})

	self.c.Refresh(types.RefreshOptions{
		Scope: []types.RefreshableView{types.COMMIT_FILES},
		Then: func() error {
			// The user may have gone elsewhere while the files were listed.
			if self.c.Context().Current() != self.context || self.c.Context().CurrentSide() != side {
				return nil
			}
			// A glob that hides the file is lifted while the file is open.
			if glob := commitFiles.Glob(); glob != nil && !glob.Matches(target.Path) {
				commitFiles.SetGlobAside()
			}
			path := filetree.InternalTreePathForFilePath(filepath.ToSlash(target.Path), self.c.UserConfig().Gui.ShowRootItemInFileTree)
			commitFiles.CommitFileTreeViewModel.ExpandToPath(path)
			index, found := commitFiles.CommitFileTreeViewModel.GetIndexForPath(path)
			if !found {
				commitFiles.PutGlobBack()
				self.c.Toast(self.c.Tr.CommitViewFileNotListed)
				return nil
			}
			commitFiles.SetSelection(index)
			self.c.PostRefreshUpdate(commitFiles)

			self.revealInFileDiff(target)
			self.c.Context().Push(commitFiles, types.OnFocusOpts{})
			self.c.Context().Push(self.context, types.OnFocusOpts{})
			self.context.CommitViewReturn = back
			return nil
		},
	})
}

// revealInFileDiff has the file's diff, which is about to be rendered, shown with the target's line
// selected, or its first change.
func (self *MainViewController) revealInFileDiff(target *context.CommitViewTarget) {
	pane := self.context
	view := pane.GetView()
	side := filediff.SideNew
	place := func(viewLine int) {
		if review := pane.Review; review != nil {
			if target.Line != nil && review.Text {
				review.Restore(side, target.Line.Position)
			} else {
				review.Side = side
			}
		}
		pane.ResetDiffSelectMode()
		self.c.Helpers().DiffLine.ShowSelectionAtLine(view, viewLine, true)
	}
	if target.Line == nil {
		self.c.Helpers().DiffLine.RevealChangeLineAtOrdinal(view, 0, place, nil)
		return
	}
	side = target.Line.Side
	info := target.Line.Info
	info.Path = filepath.Join(self.c.Git().RepoPaths.WorktreePath(), target.Path)
	self.c.Helpers().DiffLine.RevealDiffLineOnRerender(view, info, place)
}

// returnToCommitView goes back from a file opened from a commit's page to the page.
func (self *MainViewController) returnToCommitView(back *context.CommitViewReturn) {
	self.context.CommitViewReturn = nil
	self.c.Contexts().CommitFiles.PutGlobBack()
	self.context.RestorePlace = back.Place
	self.c.Context().Push(back.Parent, types.OnFocusOpts{})
	self.c.Context().Push(self.context, types.OnFocusOpts{})
	self.context.JumpPlace = back.Jump
}

// forgetCommitViewReturn drops the pane's way back to the page, when the file opened from it is left in another
// way. The diff editor shows the same file, so going there or back from there keeps the way back.
func forgetCommitViewReturn(c *ControllerCommon, pane *context.MainContext, newContextKey types.ContextKey) {
	if pane.CommitViewReturn == nil || newContextKey == c.Contexts().DiffEditor.GetKey() || newContextKey == pane.GetKey() {
		return
	}
	pane.CommitViewReturn = nil
	// In the list of files the file that was opened stays in view.
	if commitFiles := c.Contexts().CommitFiles; newContextKey != commitFiles.GetKey() {
		commitFiles.PutGlobBack()
	}
}

// textOfSpans returns what copying a selection of a commit's page puts on the clipboard: its text
// as shown, and the rows of each file's diff as they are copied from the file's own view.
func (self *MainViewController) textOfSpans(spans []context.CopySpan, source types.FocusedMainViewDiffSource) string {
	var ranges [][2]int
	hasText := false
	for _, span := range spans {
		if span.Text == "" {
			ranges = append(ranges, [2]int{span.First, span.Last})
		} else {
			hasText = true
		}
	}
	diffs := self.c.Helpers().DiffLine.PlainDiffsOfRanges(self.context.GetView(), ranges,
		func(paths []string) string { return source.PlainDiff(self.context, paths) })
	text := ""
	for _, span := range spans {
		if span.Text == "" {
			text += diffs[0]
			diffs = diffs[1:]
		} else {
			text += span.Text
		}
	}
	// As in a file's own view, only a selection that is all diff loses its +/- column.
	if !hasText && text != "" {
		text = dropDiffPrefix(text)
	}
	return text
}

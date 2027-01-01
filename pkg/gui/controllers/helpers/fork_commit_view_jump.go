package helpers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: a commit's page is read only as far as it is looked at, and each part of it costs git
// commands, so a jump reads on until it reaches its target instead of reading the page to the
// end first.

// ReadOnToFind reads the view's render on until find has a target that has a screenful below it,
// which putting it at the top of the view takes, or until the content ends, and calls then with
// the target if there is one. It gives up when the view is given other content.
func (self *DiffLineHelper) ReadOnToFind(view *gocui.View, find func() (int, bool), then func(target int)) {
	self.readOnToFind(view, find, func(target int, found bool) {
		if found {
			then(target)
		}
	})
}

// readOnToFind is ReadOnToFind, which also calls then when the content is read to its end and find
// has no target, with found false. Fork: that is how Next and Previous occurrence go on to the
// first or the last one (see GotoOccurrence).
func (self *DiffLineHelper) readOnToFind(view *gocui.View, find func() (int, bool), then func(target int, found bool)) {
	manager := self.c.GetViewBufferManagerForView(view)
	if manager == nil {
		return
	}
	key := manager.GetTaskKey()
	var attempt func()
	attempt = func() {
		if manager.GetTaskKey() != key {
			return
		}
		loading := manager.IsLoading()
		target, ok := find()
		if ok && (!loading || view.ViewLinesHeight() >= target+view.InnerHeight()) {
			then(target, true)
			return
		}
		if !loading {
			then(0, false)
			return
		}
		manager.ReadLinesThen(view.LinesHeight()+2*view.InnerHeight(), func() {
			self.c.OnUIThread(func() error {
				attempt()
				return nil
			})
		})
	}
	attempt()
}

// JumpToFileInCommitView goes to the diff of the file that a line of the page's list links to,
// which the link states by its full path in the repository. In the focused pane it remembers that
// line, which Escape goes back to (see MainContext.JumpPlace).
func (self *DiffLineHelper) JumpToFileInCommitView(pane *context.MainContext, path string) {
	view := pane.GetView()
	var origin context.CommitViewPlace
	if review := pane.Review; view.Highlight && review != nil && review.ListLine != nil {
		if line, ok := review.ListLine(path); ok {
			// A click can be on another line than the cursor's.
			selected, _ := view.BufferLineForViewLine(view.SelectedLineIdx())
			if clicked, _ := view.BufferLineForViewLine(line); clicked != selected {
				pane.ResetDiffSelectMode()
				self.ShowSelectionAtLine(view, line, false)
			}
			origin = review.JumpOrigin()
		}
	}
	absolute := filepath.Join(self.c.Git().RepoPaths.WorktreePath(), path)
	self.ReadOnToFind(view,
		func() (int, bool) { return self.StartOfFileInDiff(view, absolute) },
		func(target int) {
			self.PlaceNavigationTarget(pane, target, true)
			// The pane may have lost the focus while the page was read.
			if origin != nil && view.Highlight {
				pane.JumpPlace = origin
			}
		})
}

// ClickCommitViewListLink is a click on a line of the page's file list. It focuses the pane that
// isn't focused, on the clicked line, so that Escape returns there as after a click in the focused
// pane.
func (self *DiffLineHelper) ClickCommitViewListLink(pane *context.MainContext, path string) {
	current := self.c.Context().Current()
	kind := current.GetKind()
	if current.GetKey() != pane.GetKey() && (kind == types.SIDE_CONTEXT || kind == types.MAIN_CONTEXT) &&
		pane.Review != nil && pane.Review.ListLine != nil {
		if line, ok := pane.Review.ListLine(path); ok {
			pane.ClearSearchString()
			self.c.Context().Push(pane, types.OnFocusOpts{})
			self.EstablishSelection(pane, line)
		}
	}
	self.JumpToFileInCommitView(pane, path)
}

// AdjacentFileInCommitView is AdjacentFile for a commit's page, whose text above the first file
// belongs to no file: the next file from there is the first one. The page is focused on its top
// line, so this is where next-file is first pressed.
func (self *DiffLineHelper) AdjacentFileInCommitView(view *gocui.View, anchorViewLine int, forward bool) (int, bool) {
	if anchor, ok := view.BufferLineForViewLine(anchorViewLine); ok && forward {
		if starts := fileStarts(self.filePaths(view)); len(starts) > 0 && anchor < starts[0].row {
			return view.ViewLineForBufferLine(starts[0].row)
		}
	}
	return self.AdjacentFile(view, anchorViewLine, forward)
}

// GotoOccurrence moves the view to the next or the previous occurrence of the text filter, from the
// cursor: the next one is the first stop below the cursor, and the previous one the last above it.
// Past the last one the next goes to the first, and before the first the previous goes to the last.
// It reads the view's render on as far as needed to find one (see readOnToFind).
func (self *DiffLineHelper) GotoOccurrence(view *gocui.View, forward bool) error {
	cursor := view.SelectedLineIdx()
	self.readOnToFind(view,
		func() (int, bool) {
			target, found := 0, false
			for i := range view.OccurrenceCount() {
				y, ok := view.OccurrenceViewLine(i)
				if !ok {
					continue
				}
				if forward && y > cursor && (!found || y < target) || !forward && y < cursor && (!found || y > target) {
					target, found = y, true
				}
			}
			return target, found
		},
		func(target int, found bool) {
			if !found {
				// Past the end, or before the start, it starts again from the other end.
				target = -1
				for i := range view.OccurrenceCount() {
					y, ok := view.OccurrenceViewLine(i)
					if ok && (target < 0 || forward && y < target || !forward && y > target) {
						target = y
					}
				}
				if target < 0 {
					return
				}
			}
			for i := range view.OccurrenceCount() {
				if y, ok := view.OccurrenceViewLine(i); ok && y == target {
					view.SelectOccurrence(i, -1)
					return
				}
			}
		})
	return nil
}

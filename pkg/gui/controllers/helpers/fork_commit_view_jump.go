package helpers

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
)

// Fork: a commit's page is read only as far as it is looked at, and each part of it costs git
// commands, so a jump reads on until it reaches its target instead of reading the page to the
// end first.

// ReadOnToFind reads the view's render on until find has a target that has a screenful below it,
// which putting it at the top of the view takes, or until the content ends, and calls then with
// the target if there is one. It gives up when the view is given other content.
func (self *DiffLineHelper) ReadOnToFind(view *gocui.View, find func() (int, bool), then func(target int)) {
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
			then(target)
			return
		}
		if !loading {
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
// which the link states by its full path in the repository.
func (self *DiffLineHelper) JumpToFileInCommitView(pane types.DiffPaneContext, path string) {
	view := pane.GetView()
	absolute := filepath.Join(self.c.Git().RepoPaths.WorktreePath(), path)
	self.ReadOnToFind(view,
		func() (int, bool) { return self.StartOfFileInDiff(view, absolute) },
		func(target int) { self.PlaceNavigationTarget(pane, target, true) })
}

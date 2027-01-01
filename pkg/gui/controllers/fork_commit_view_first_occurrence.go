package controllers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/filetree"
)

// Fork: when a commit's files are entered from the Commits panel with a text filter, the first file that
// Git names for the text is selected, as a path filter selects its path (see enterListing). Git is asked
// on a worker, so the panel is not held up; the selection moves when Git answers, if the panel still lists
// the same commit and its selection has not been moved since. A full listing and a path filter are left as
// they are.
func (self *SwitchToDiffFilesController) selectFirstOccurrenceFile(commitFiles *context.CommitFilesContext, ref models.Ref) {
	text := self.c.Modes().Filtering.GetText()
	if text == "" || ref == nil || self.c.Modes().Filtering.GetPath() != "" || !commitFiles.ShowsOccurrences() {
		return
	}
	from, to := commitFiles.GetFromAndToForDiff()
	selected := commitFiles.GetSelectedPath()
	git, generation := self.c.Git(), self.c.State().GetRepoGeneration()
	self.c.OnWorker(func(gocui.Task) error {
		paths, err := git.Commit.FilesWithTextChange(from, to, text, nil)
		if err != nil {
			self.c.Log.Error(err)
			return nil
		}
		self.c.OnUIThread(func() error {
			if self.c.State().GetRepoGeneration() != generation || !commitFiles.ShowsOccurrences() ||
				commitFiles.GetRef() == nil || commitFiles.GetRef().RefName() != ref.RefName() ||
				commitFiles.GetSelectedPath() != selected || len(paths) == 0 {
				return nil
			}
			// Git's order is the page's, so this is the file that the page was shown at.
			showRootItem := self.c.UserConfig().Gui.ShowRootItemInFileTree
			tree := commitFiles.CommitFileTreeViewModel
			tree.ExpandToPath(filetree.InternalTreePathForFilePath(paths[0], showRootItem))
			tree.SelectPath(paths[0], showRootItem)
			self.c.PostRefreshUpdate(commitFiles)
			return nil
		})
		return nil
	})
}

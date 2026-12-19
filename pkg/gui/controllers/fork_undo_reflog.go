package controllers

import (
	"errors"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: undo and redo read HEAD's reflog from Git when the key is pressed. Upstream read the
// model's ReflogCommits, which is loaded when the Reflog panel refreshes; with automatic
// refresh off, a commit made outside lazygitk was then missing, and undo worked from a stale
// history. The read is the reflog loader's full listing, with no filter, on a worker under a
// waiting status. The actions are then parsed and run on the UI thread, which refuses when the
// repository changed meanwhile, as the other fork flows do.
func (self *UndoController) withHeadReflog(handle func(reflogCommits []*models.Commit) error) error {
	c := self.c
	git := c.Git()
	generation := c.State().GetRepoGeneration()
	return c.WithWaitingStatus(c.Tr.ReadingReflog, func(gocui.Task) error {
		commits, _, err := git.Loaders.ReflogCommitLoader.GetReflogCommits(&utils.StringPool{}, nil, "", "")
		if err != nil {
			return err
		}
		c.OnUIThread(func() error {
			if c.Git() != git || c.State().GetRepoGeneration() != generation {
				return errors.New(c.Tr.HistoryRepositoryChanged)
			}
			return handle(commits)
		})
		return nil
	})
}

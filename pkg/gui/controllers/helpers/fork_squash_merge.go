package helpers

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/samber/lo"
)

// Fork: a squash stopped at conflicts has no operation state that Git tracks,
// so `g o` offers its abort on its own; see git_commands/fork_squash_merge.go.

// SquashMergeStoppedInModel reports whether the model shows a squash stopped at
// conflicts. The options menu and its disabled reason run on the UI thread, so
// this reads the Files model and checks only that SQUASH_MSG exists. The abort
// asks Git again.
func (self *MergeAndRebaseHelper) SquashMergeStoppedInModel() bool {
	if !self.c.Model().WorkingTreeStateAtLastCommitRefresh.None() {
		return false
	}
	if !lo.SomeBy(self.c.Model().Files, func(file *models.File) bool { return file.HasMergeConflicts }) {
		return false
	}
	exists, err := self.c.OS().FileExists(filepath.Join(self.c.Git().RepoPaths.WorktreeGitDirPath(), "SQUASH_MSG"))
	return err == nil && exists
}

// squashMergeOptionsMenu offers the abort of a stopped squash merge, its only
// operation.
func (self *MergeAndRebaseHelper) squashMergeOptionsMenu() error {
	return self.c.Menu(types.CreateMenuOptions{
		Title: self.c.Tr.MergeOptionsTitle,
		Items: []*types.MenuItem{{
			Label:     fmt.Sprintf(self.c.Tr.AbortMenuItem, "squash merge"),
			CommandID: "operation.abort",
			Verb:      "abort",
			Keys:      menuKey('a'),
			OnPress:   self.abortSquashMerge,
		}},
	})
}

// abortSquashMerge runs on a worker. It refreshes as after a merge abort.
func (self *MergeAndRebaseHelper) abortSquashMerge() error {
	return self.c.WithWaitingStatus(self.c.Tr.MergingStatus, func(gocui.Task) error {
		cmd, err := self.c.Git().Status.SquashMergeAbortCommand()
		if err == nil {
			err = cmd.Run()
		}
		err = squashAbortError(self.c, err)
		self.refreshAfterMergeOrRebase(capturedRebaseRefreshOptions(err == nil), true)
		self.RecordWhetherMergeOrRebaseStartedInLazygit()
		return err
	})
}

// squashAbortError adds the way out when Git refuses the abort because a file
// was staged and then edited again. Other errors stay Git's alone.
func squashAbortError(c *HelperCommon, err error) error {
	if err != nil && strings.Contains(err.Error(), "not uptodate") {
		return fmt.Errorf("%s\n%w", c.Tr.SquashMergeNotAborted, err)
	}
	return err
}

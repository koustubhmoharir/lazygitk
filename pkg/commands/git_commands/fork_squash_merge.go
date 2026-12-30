package git_commands

import (
	"errors"
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
)

// Fork: a squash merge that stops at conflicts writes SQUASH_MSG and no
// MERGE_HEAD, so `git merge --abort` refuses it. `git reset --merge` restores
// the index and the files, and removes SQUASH_MSG.

var ErrSquashMergeNotStopped = errors.New("the squash merge is not stopped at conflicts")

// IsSquashMergeStoppedAtConflicts reports whether a squash merge is stopped at
// conflicts. Git keeps SQUASH_MSG after a squash that merged cleanly, so the
// unmerged files are what tell a stop apart.
func (self *StatusCommands) IsSquashMergeStoppedAtConflicts() (bool, error) {
	if !self.WorkingTreeState().None() {
		return false, nil
	}
	exists, err := self.os.FileExists(filepath.Join(self.repoPaths.WorktreeGitDirPath(), "SQUASH_MSG"))
	if err != nil || !exists {
		return false, err
	}
	unmerged, err := self.UnmergedPaths()
	return len(unmerged) > 0, err
}

// SquashMergeAbortCommand checks again that the squash is stopped at conflicts,
// and returns the command that aborts it. The check is repeated because the
// caller may have looked a while ago.
func (self *StatusCommands) SquashMergeAbortCommand() (*oscommands.CmdObj, error) {
	stopped, err := self.IsSquashMergeStoppedAtConflicts()
	if err != nil {
		return nil, err
	}
	if !stopped {
		return nil, ErrSquashMergeNotStopped
	}
	return self.cmd.New(NewGitCmd("reset").Arg("--merge").ToArgv()).
		SetWd(self.repoPaths.WorktreePath()).DisableLockRetries(), nil
}

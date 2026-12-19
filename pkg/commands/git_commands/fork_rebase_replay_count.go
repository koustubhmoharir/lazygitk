package git_commands

import (
	"strconv"
	"strings"
)

// Fork: the g i menu labels each start with the number of commits that the rebase replays
// after its pause (see fork_interactive_rebase_menu.go). The count is read-only and leaves no
// log entry.

// CountCommitsAbove returns how many commits lie above base on HEAD, that is base..HEAD. A
// rebase that starts at base replays them. base must be a full object ID.
func (self *CommitCommands) CountCommitsAbove(base string) (int, error) {
	if err := validateObjectID(base); err != nil {
		return 0, err
	}
	out, err := self.cmd.New(NewGitCmd("rev-list").Arg("--count", base+"..HEAD").ToArgv()).DontLog().RunWithOutput()
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(out))
}

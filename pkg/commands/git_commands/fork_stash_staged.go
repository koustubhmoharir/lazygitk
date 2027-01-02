package git_commands

import (
	"fmt"
	"strings"
)

// Fork: a stash's staged changes are the difference between its HEAD commit and its index
// commit, which is its second parent. Applying or popping it without --index gives them back
// unstaged, except for new files, which come back staged. The stash question says which.

// StashStagedChange is a file that a stash had staged. Added means it was a new file.
type StashStagedChange struct {
	Path  string
	Added bool
}

// StagedChangesOf returns the changes that the stash with the given commit hash had staged.
// Nothing is returned when it had none.
func (self *StashCommands) StagedChangesOf(hash string) ([]StashStagedChange, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--name-status", "-z", "--no-renames", "--no-ext-diff", "--no-textconv").
		Arg(hash+"^1", hash+"^2", "--").
		ToArgv()

	output, _, err := self.cmd.New(cmdArgs).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	return parseStashStagedChanges(output)
}

// parseStashStagedChanges reads the output of git diff --name-status -z: a status and a path,
// each ended by a NUL.
func parseStashStagedChanges(output string) ([]StashStagedChange, error) {
	if output == "" {
		return nil, nil
	}
	fields := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	if len(fields)%2 != 0 {
		return nil, fmt.Errorf("unexpected output of git diff for a stash: %q", output)
	}
	changes := make([]StashStagedChange, 0, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		changes = append(changes, StashStagedChange{Path: fields[i+1], Added: fields[i] == "A"})
	}
	return changes, nil
}

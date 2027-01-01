package git_commands

import (
	"fmt"
	"strings"
)

// Fork: the files that name a text in a commit's change are the ones whose occurrences the page of
// the commit shows (see gui/fork_commit_view_occurrences.go). Git names a file when the number of
// times the text occurs in it changes between the two revisions (-S), which is the test the
// occurrences are found by. The file names are those that the page lists (see ChangedFilesBetween).

// FilesWithTextChange returns the paths, in the order of the page, of the files, among the paths if any, whose number of
// occurrences of the text changes from `from` to `to`. The text is literal and case-sensitive, and
// the files are named as the page lists them: a rename is named by its new path.
func (self *CommitCommands) FilesWithTextChange(from string, to string, text string, paths []string) ([]string, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--no-color", "--name-only", "-z", "--no-textconv").
		Arg(fmt.Sprintf("--find-renames=%d%%", self.UserConfig().Git.RenameSimilarityThreshold)).
		Arg("-S"+text).
		Arg(from, to).
		Arg("--").
		Arg(paths...).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	// Standard output alone, so that a warning of git's is not read as a path.
	output, _, err := self.cmd.New(cmdArgs).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(output, func(r rune) bool { return r == 0 }), nil
}

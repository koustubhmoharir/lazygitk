package git_commands

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

// Fork: what a folder's page of the built-in view lists is read from git's diff of the comparison
// that the Files panel shows: HEAD and the working tree, HEAD and the index, or the index and the
// working tree (see controllers/fork_working_folder_listing.go). Each is one git command, run on
// the render's goroutine.

// ChangedFilesOfComparison returns the files under paths that differ in the comparison, as git's raw
// diff records them, with their modes, objects and line counts. Git pairs renames by its own
// similarity, which the caller checks against the files' own. Without a commit (headUnborn) the
// committed side is the empty tree.
func (self *WorkingTreeCommands) ChangedFilesOfComparison(comparison WorkingFileComparison, headUnborn bool, paths []string) ([]ChangedFile, error) {
	base := "HEAD"
	if headUnborn {
		base = models.EmptyTreeCommitHash
	}
	var args []string
	switch comparison {
	case ComparisonCommittedWorking:
		args = []string{base}
	case ComparisonCommittedStaged:
		args = []string{"--cached", base}
	case ComparisonStagedWorking:
	default:
		panic("unknown working file comparison")
	}
	return self.changedFiles(args, paths)
}

// ChangedFilesOfRevisions returns the files under paths that differ in the comparison that
// RevisionDiff makes, as git's raw diff records them. Its ends are the same as RevisionDiff's, so
// the files are those that its diff shows.
func (self *WorkingTreeCommands) ChangedFilesOfRevisions(r RevisionComparison, paths []string) ([]ChangedFile, error) {
	return self.changedFiles(r.revisions(), paths)
}

// changedFiles runs git's diff with args ahead of the paths, read as literal pathspecs, and parses
// the raw records and line counts that it writes.
func (self *WorkingTreeCommands) changedFiles(args []string, paths []string) ([]ChangedFile, error) {
	cmdArgs := NewGitCmd("diff").
		Arg("--no-ext-diff", "--no-color", "--raw", "--numstat", "-z", "--no-abbrev").
		ArgIf(self.UserConfig().Git.IgnoreWhitespaceInDiffView, "--ignore-all-space").
		Arg(fmt.Sprintf("--find-renames=%d%%", self.UserConfig().Git.RenameSimilarityThreshold)).
		Arg(args...).
		Arg("--").
		Arg(paths...).
		Dir(self.repoPaths.worktreePath).
		ToArgv()

	// Standard output alone, so that a warning of git's is not read as a record.
	output, _, err := self.cmd.New(cmdArgs).AddEnvVars(literalPathspecsEnv).DontLog().RunWithOutputs()
	if err != nil {
		return nil, err
	}
	return parseChangedFiles(output)
}

// SubmoduleHead returns the commit that the submodule at path has checked out. It is an error when
// the submodule is not checked out: then git would answer for the repository that contains it.
func (self *WorkingTreeCommands) SubmoduleHead(path string) (string, error) {
	cmdArgs := NewGitCmd("rev-parse").
		Arg("--show-prefix", "--verify", "HEAD").
		Dir(filepath.Join(self.repoPaths.worktreePath, path)).
		ToArgv()

	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}
	// The prefix of the directory inside the repository git found: empty when it is the submodule's own.
	prefix, head, ok := strings.Cut(output, "\n")
	if !ok || prefix != "" {
		return "", fmt.Errorf("submodule %s is not checked out", path)
	}
	return strings.TrimSpace(head), nil
}

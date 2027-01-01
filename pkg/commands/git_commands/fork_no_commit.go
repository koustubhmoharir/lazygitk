package git_commands

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
)

// Fork: cherry-pick and revert without committing. Git 2.51 leaves these states behind:
//   - A pick with a conflict, or a refusal because of unstaged changes, in a command of one
//     commit leaves no state. In a command of several, .git/sequencer/todo lists the commit
//     that stopped first, then the commits that were not applied.
//   - git revert --no-commit leaves REVERT_HEAD even when it succeeds. Neither command
//     leaves CHERRY_PICK_HEAD.
// So the state is read, and then removed with --quit, before anything else is done: a
// stopped command leaves nothing to continue, because the conflicts are resolved and
// committed as usual. A merge, rebase or other operation in progress is refused before the
// command starts, so --quit never removes its state.

// NoCommitKind is the command that runs without committing.
type NoCommitKind int

const (
	NoCommitCherryPick NoCommitKind = iota
	NoCommitRevert
)

// NoCommitCommit is a commit that the command names, with its subject.
type NoCommitCommit struct {
	Hash    string
	Subject string
}

// NoCommitResult is what the command left behind, after its state was removed.
type NoCommitResult struct {
	// Stopped is true when the command did not apply every commit: it stopped on conflicts,
	// was refused, or was stopped.
	Stopped bool
	// Conflicts is true when the command left unmerged files. It is false when there were
	// some before: Git refuses the command then.
	Conflicts bool
	// NotApplied lists the commits that were not applied, the one that stopped first, then
	// the ones after it. It is empty when the command succeeded.
	NotApplied []NoCommitCommit
	// Applied is the number of commits that were applied, including the changes that stay
	// staged before the one that stopped.
	Applied int
	// GitSaid is Git's error text when the command failed.
	GitSaid string
	// IndexChanged is true when the index differs from before the command.
	IndexChanged bool
}

// RunWithoutCommit runs a cherry-pick or revert built with --no-commit, and reports what it
// left. The command's own result is in the NoCommitResult; the error is for failures of
// lazygitk's own reads.
func (self *GitCommon) RunWithoutCommit(cmd *oscommands.CmdObj, kind NoCommitKind, requested []NoCommitCommit) (NoCommitResult, error) {
	before, err := self.indexListing()
	if err != nil {
		return NoCommitResult{}, err
	}
	unmergedBefore, err := self.hasUnmergedFiles()
	if err != nil {
		return NoCommitResult{}, err
	}
	_, stderr, runErr := cmd.RunWithOutputs()
	after, err := self.indexListing()
	if err != nil {
		return NoCommitResult{}, err
	}
	unmerged, err := self.hasUnmergedFiles()
	if err != nil {
		return NoCommitResult{}, err
	}
	todo, err := self.sequencerTodoCommits()
	if err != nil {
		return NoCommitResult{}, err
	}
	if err := self.quitNoCommitState(kind); err != nil {
		return NoCommitResult{}, err
	}

	unmerged = unmerged && !unmergedBefore
	result := NoCommitResult{Conflicts: unmerged, IndexChanged: before != after}
	if runErr == nil && !unmerged && len(todo) == 0 {
		result.Applied = len(requested)
		return result, nil
	}
	result.Stopped = true
	result.NotApplied = todo
	if len(todo) == 0 {
		// A command of one commit has no sequencer: the commit it was given is the one not applied.
		result.NotApplied = requested
	}
	result.Applied = len(requested) - len(result.NotApplied)
	if runErr != nil {
		result.GitSaid = strings.TrimSpace(stderr)
		if result.GitSaid == "" {
			result.GitSaid = runErr.Error()
		}
	}
	return result, nil
}

// RevertWithoutCommit returns the command for git revert --no-commit of the hashes, in the
// order given, which is the order Git reverts them in. A merge is reverted against its first
// parent, as Revert does.
func (self *CommitCommands) RevertWithoutCommit(hashes []string, isMerge bool) *oscommands.CmdObj {
	cmdArgs := NewGitCmd("revert").
		Arg("--no-commit").
		ArgIf(isMerge, "-m", "1").
		Arg(hashes...).
		ToArgv()

	return self.cmd.New(cmdArgs)
}

// indexListing returns the index entries, which change when the index does.
func (self *GitCommon) indexListing() (string, error) {
	args := NewGitCmd("ls-files").Arg("-s", "-z").ToArgv()
	return self.cmd.New(args).DontLog().RunForStdout()
}

func (self *GitCommon) hasUnmergedFiles() (bool, error) {
	args := NewGitCmd("ls-files").Arg("-u", "-z").ToArgv()
	output, err := self.cmd.New(args).DontLog().RunForStdout()
	return output != "", err
}

// sequencerTodoCommits returns the pick or revert lines of sequencer/todo, in the order Git
// applies them, or none when there is no sequencer.
func (self *GitCommon) sequencerTodoCommits() ([]NoCommitCommit, error) {
	content, err := os.ReadFile(filepath.Join(self.repoPaths.WorktreeGitDirPath(), sequencerTodoPath))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var commits []NoCommitCommit
	for _, line := range strings.Split(string(content), "\n") {
		fields := strings.SplitN(strings.TrimSpace(line), " ", 3)
		if len(fields) < 2 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		switch fields[0] {
		case "pick", "p", "revert", "r":
			commit := NoCommitCommit{Hash: fields[1]}
			if len(fields) == 3 {
				commit.Subject = fields[2]
			}
			commits = append(commits, commit)
		}
	}
	return commits, nil
}

// quitNoCommitState removes the state of a cherry-pick or revert, if there is one, with
// --quit. It keeps the index as it is.
func (self *GitCommon) quitNoCommitState(kind NoCommitKind) error {
	name, headFile := "cherry-pick", "CHERRY_PICK_HEAD"
	if kind == NoCommitRevert {
		name, headFile = "revert", "REVERT_HEAD"
	}
	gitDir := self.repoPaths.WorktreeGitDirPath()
	for _, path := range []string{sequencerTodoPath, headFile} {
		if _, err := os.Stat(filepath.Join(gitDir, path)); err == nil {
			args := NewGitCmd(name).Arg("--quit").ToArgv()
			return self.cmd.New(args).Run()
		}
	}
	return nil
}

package git_commands

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/utils"
)

// Fork: the commands of F2 on a worktree (controllers/fork_worktree_edit_menu.go and
// helpers/fork_worktree_edit.go). Paths are passed after "--", and a lock reason after
// "--reason=", so that a value starting with a dash is never read as an option.

// WorktreeLock is the lock of a worktree, as `git worktree list --porcelain` shows it.
type WorktreeLock struct {
	Locked bool
	// Reason is the reason that was given when locking, as Git has it. It can have line breaks.
	Reason string
}

// LockOf reads the lock of the worktree at path from Git. A worktree that Git does not list has
// no lock.
func (self *WorktreeCommands) LockOf(path string) (WorktreeLock, error) {
	cmdArgs := NewGitCmd("worktree").Arg("list", "--porcelain").ToArgv()
	output, err := self.cmd.New(cmdArgs).DontLog().RunWithOutput()
	if err != nil {
		return WorktreeLock{}, err
	}
	lock, _ := parseWorktreeLock(output, path)
	return lock, nil
}

// parseWorktreeLock finds the lock of the worktree at path in porcelain output. A reason is C-quoted
// when it has special characters, and is unquoted here.
func parseWorktreeLock(porcelain string, path string) (WorktreeLock, bool) {
	inWorktree := false
	for _, line := range strings.Split(utils.NormalizeLinefeeds(porcelain), "\n") {
		if line == "" {
			inWorktree = false
			continue
		}
		if listed, ok := strings.CutPrefix(line, "worktree "); ok {
			inWorktree = listed == path
			continue
		}
		if !inWorktree {
			continue
		}
		if line == "locked" {
			return WorktreeLock{Locked: true}, true
		}
		if reason, ok := strings.CutPrefix(line, "locked "); ok {
			return WorktreeLock{Locked: true, Reason: unquoteLockReason(reason)}, true
		}
	}
	return WorktreeLock{}, false
}

func unquoteLockReason(reason string) string {
	if !strings.HasPrefix(reason, `"`) {
		return reason
	}
	unquoted, err := strconv.Unquote(reason)
	if err != nil {
		return reason
	}
	return unquoted
}

// Move moves the worktree at worktreePath to newPath, which must not exist: Git would move it into an
// existing folder. Missing parent folders are created, and removed again when Git fails. Git refuses
// to move a worktree with submodules, even when forced (see HasSubmoduleModules).
func (self *WorktreeCommands) Move(worktreePath string, newPath string) error {
	parent := filepath.Dir(newPath)
	created := topMissingFolder(parent)
	err := os.MkdirAll(parent, 0o755)
	if err == nil {
		cmdArgs := NewGitCmd("worktree").Arg("move", "--", worktreePath, newPath).ToArgv()
		err = self.cmd.New(cmdArgs).Run()
	}
	if err != nil && created != "" {
		removeEmptyFolders(parent, created)
	}
	return err
}

// topMissingFolder returns the highest folder of path that does not exist, or "" when path exists.
func topMissingFolder(path string) string {
	top := ""
	for dir := path; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(dir); err == nil {
			return top
		}
		top = dir
		if filepath.Dir(dir) == dir {
			return top
		}
	}
}

// removeEmptyFolders removes folder and its parents up to and including top. It stops at the first
// folder that is not empty, so that nothing but what was created is removed.
func removeEmptyFolders(folder string, top string) {
	for {
		if err := os.Remove(folder); err != nil || folder == top {
			return
		}
		folder = filepath.Dir(folder)
	}
}

// Lock locks the worktree at worktreePath, with reason when it is not empty.
func (self *WorktreeCommands) Lock(worktreePath string, reason string) error {
	cmdArgs := NewGitCmd("worktree").Arg("lock").
		ArgIf(reason != "", "--reason="+reason).
		Arg("--", worktreePath).
		ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// Unlock unlocks the worktree at worktreePath.
func (self *WorktreeCommands) Unlock(worktreePath string) error {
	cmdArgs := NewGitCmd("worktree").Arg("unlock", "--", worktreePath).ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// Repair makes the worktree whose folder was moved by hand point at folder. Git refuses when folder
// is not a worktree, so callers check it with FolderNamesGitDir first.
func (self *WorktreeCommands) Repair(folder string) error {
	cmdArgs := NewGitCmd("worktree").Arg("repair", "--", folder).ToArgv()

	return self.cmd.New(cmdArgs).Run()
}

// GitDirOfWorktree returns the git dir of the worktree at path, which is a folder under the common git
// dir's worktrees folder. Its gitdir file names the worktree's .git file, so this finds the git dir of
// a worktree whose folder is missing too.
func (self *WorktreeCommands) GitDirOfWorktree(path string) (string, bool) {
	worktreesDir := filepath.Join(self.repoPaths.RepoGitDirPath(), "worktrees")
	entries, err := os.ReadDir(worktreesDir)
	if err != nil {
		return "", false
	}
	for _, entry := range entries {
		gitDir := filepath.Join(worktreesDir, entry.Name())
		named, ok := readGitFilePath(filepath.Join(gitDir, "gitdir"), gitDir)
		if ok && SamePath(filepath.Dir(named), path) {
			return gitDir, true
		}
	}
	return "", false
}

// FolderNamesGitDir reports whether the .git file of folder names gitDir, so that folder is the
// worktree of that git dir. Relative paths are resolved as Git resolves them.
func FolderNamesGitDir(folder string, gitDir string) bool {
	named, ok := readGitFilePath(filepath.Join(folder, ".git"), folder)
	return ok && SamePath(named, gitDir)
}

// readGitFilePath reads a file of the form "gitdir: <path>", or "<path>" in a gitdir file, and returns
// the path, resolved against base when it is relative.
func readGitFilePath(file string, base string) (string, bool) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", false
	}
	value := strings.TrimSpace(string(content))
	value, _ = strings.CutPrefix(value, "gitdir: ")
	if value == "" {
		return "", false
	}
	if !filepath.IsAbs(value) {
		value = filepath.Join(base, value)
	}
	return filepath.Clean(value), true
}

// HasSubmoduleModules reports whether the git dir of a worktree has the modules folder that Git
// checks before it moves a worktree, which exists once a submodule has been updated.
func HasSubmoduleModules(gitDir string) bool {
	info, err := os.Stat(filepath.Join(gitDir, "modules"))
	return err == nil && info.IsDir()
}

// SamePath reports whether a and b are the same folder or file. Links are followed for the part of
// a path that exists, so a path that is missing can be compared with one that is not.
func SamePath(a string, b string) bool {
	return canonicalPath(a) == canonicalPath(b)
}

func canonicalPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return filepath.Clean(path)
	}
	rest := ""
	for dir := abs; ; {
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.Join(resolved, rest)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return abs
		}
		rest = filepath.Join(filepath.Base(dir), rest)
		dir = parent
	}
}

package git_commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// worktreeEditTest returns a repository with one commit, and the commands of its worktrees.
func worktreeEditTest(t *testing.T) (string, *WorktreeCommands) {
	t.Helper()
	root := initHistoricalRepo(t)
	writeTestFile(t, filepath.Join(root, "tracked"), []byte("one\n"), 0o644)
	gitTest(t, root, "add", "tracked")
	gitTest(t, root, "commit", "-qm", "one")
	return root, NewWorktreeCommands(branchSyncTestCommands(t, root).GitCommon)
}

// addWorktree adds a linked worktree at path, detached, so that its name needs no branch name.
func addWorktree(t *testing.T, root string, path string) string {
	t.Helper()
	gitTest(t, root, "worktree", "add", "-q", "--detach", path)
	return path
}

// worktreeEditNoError and worktreeEditTrue stop the test when the check fails, as require does.
func worktreeEditNoError(t *testing.T, err error) {
	t.Helper()
	if !assert.NoError(t, err) {
		t.FailNow()
	}
}

func worktreeEditTrue(t *testing.T, ok bool) {
	t.Helper()
	if !assert.True(t, ok) {
		t.FailNow()
	}
}

// listsWorktree reports whether git lists a worktree at path, which it does even when the folder is gone.
func listsWorktree(t *testing.T, root string, path string) bool {
	t.Helper()
	return strings.Contains("\n"+gitTest(t, root, "worktree", "list", "--porcelain")+"\n", "\nworktree "+path+"\n")
}

func TestParseWorktreeLock(t *testing.T) {
	porcelain := "worktree /repo\nHEAD abc\nbranch refs/heads/main\n\n" +
		"worktree /repo/plain\nHEAD abc\nbranch refs/heads/plain\nlocked\n\n" +
		"worktree /repo/reason\nHEAD abc\nbranch refs/heads/reason\nlocked on a USB disk\n\n" +
		"worktree /repo/quoted\nHEAD abc\nlocked \"say \\\"hi\\\"\"\n"

	lock, ok := parseWorktreeLock(porcelain, "/repo")
	assert.False(t, ok)
	assert.Equal(t, WorktreeLock{}, lock)

	lock, ok = parseWorktreeLock(porcelain, "/repo/plain")
	assert.True(t, ok)
	assert.Equal(t, WorktreeLock{Locked: true}, lock)

	lock, _ = parseWorktreeLock(porcelain, "/repo/reason")
	assert.Equal(t, WorktreeLock{Locked: true, Reason: "on a USB disk"}, lock)

	lock, _ = parseWorktreeLock(porcelain, "/repo/quoted")
	assert.Equal(t, WorktreeLock{Locked: true, Reason: `say "hi"`}, lock)

	_, ok = parseWorktreeLock(porcelain, "/repo/missing")
	assert.False(t, ok)
}

func TestWorktreeLockReasons(t *testing.T) {
	scenarios := []struct {
		name   string
		reason string
	}{
		{name: "none", reason: ""},
		{name: "plain", reason: "on a USB disk"},
		{name: "quoted", reason: `the "main" one`},
		{name: "line break", reason: "first\nsecond"},
		{name: "non-ASCII", reason: "sur un disque USB é ü"},
		{name: "dash", reason: "-not an option"},
	}
	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			root, commands := worktreeEditTest(t)
			path := addWorktree(t, root, filepath.Join(t.TempDir(), "linked"))

			worktreeEditNoError(t, commands.Lock(path, scenario.reason))
			lock, err := commands.LockOf(path)
			worktreeEditNoError(t, err)
			assert.Equal(t, WorktreeLock{Locked: true, Reason: scenario.reason}, lock)

			worktreeEditNoError(t, commands.Unlock(path))
			lock, err = commands.LockOf(path)
			worktreeEditNoError(t, err)
			assert.Equal(t, WorktreeLock{}, lock)
		})
	}
}

func TestWorktreeLockOfMissingFolder(t *testing.T) {
	root, commands := worktreeEditTest(t)
	path := addWorktree(t, root, filepath.Join(t.TempDir(), "linked"))
	worktreeEditNoError(t, commands.Lock(path, "usb"))
	worktreeEditNoError(t, os.RemoveAll(path))

	lock, err := commands.LockOf(path)
	worktreeEditNoError(t, err)
	assert.Equal(t, WorktreeLock{Locked: true, Reason: "usb"}, lock)
}

func TestGitDirOfWorktree(t *testing.T) {
	root, commands := worktreeEditTest(t)
	base := t.TempDir()
	path := addWorktree(t, root, filepath.Join(base, "linked with space"))
	other := addWorktree(t, root, filepath.Join(base, "other"))

	wantGitDir := gitTest(t, path, "rev-parse", "--absolute-git-dir")
	gitDir, ok := commands.GitDirOfWorktree(path)
	worktreeEditTrue(t, ok)
	assert.Equal(t, wantGitDir, gitDir)

	// The folder is gone: the id is found from the path that the gitdir file still holds.
	worktreeEditNoError(t, os.Rename(path, filepath.Join(base, "moved")))
	gitDir, ok = commands.GitDirOfWorktree(path)
	worktreeEditTrue(t, ok)
	assert.Equal(t, wantGitDir, gitDir)

	_, ok = commands.GitDirOfWorktree(filepath.Join(base, "unknown"))
	assert.False(t, ok)

	_, ok = commands.GitDirOfWorktree(other)
	assert.True(t, ok)
}

func TestFolderNamesGitDir(t *testing.T) {
	root, commands := worktreeEditTest(t)
	base := t.TempDir()
	path := addWorktree(t, root, filepath.Join(base, "linked"))
	other := addWorktree(t, root, filepath.Join(base, "other"))
	gitDir, ok := commands.GitDirOfWorktree(path)
	worktreeEditTrue(t, ok)
	otherGitDir, ok := commands.GitDirOfWorktree(other)
	worktreeEditTrue(t, ok)

	assert.True(t, FolderNamesGitDir(path, gitDir))
	assert.False(t, FolderNamesGitDir(path, otherGitDir), "another worktree's folder")
	assert.False(t, FolderNamesGitDir(root, gitDir), "the main worktree")
	assert.False(t, FolderNamesGitDir(filepath.Join(base, "empty"), gitDir), "no folder")

	// A .git file with a relative path, as Git writes it with worktree.useRelativePaths, is resolved
	// against its folder.
	gitTest(t, root, "config", "worktree.useRelativePaths", "true")
	relative := addWorktree(t, root, filepath.Join(base, "relative"))
	relativeGitDir, ok := commands.GitDirOfWorktree(relative)
	worktreeEditTrue(t, ok)
	assert.True(t, FolderNamesGitDir(relative, relativeGitDir))
	assert.True(t, FolderNamesGitDir(filepath.Join(base, "relative", "."), relativeGitDir))
}

func TestRepairWorktree(t *testing.T) {
	t.Run("points the worktree at its moved folder", func(t *testing.T) {
		root, commands := worktreeEditTest(t)
		base := t.TempDir()
		path := addWorktree(t, root, filepath.Join(base, "linked"))
		worktreeEditNoError(t, os.Rename(path, filepath.Join(base, "moved")))

		worktreeEditNoError(t, commands.Repair(filepath.Join(base, "moved")))
		assert.True(t, listsWorktree(t, root, filepath.Join(base, "moved")))
		assert.False(t, listsWorktree(t, root, path))
	})

	t.Run("a folder that is not a worktree is refused by Git", func(t *testing.T) {
		root, commands := worktreeEditTest(t)
		plain := filepath.Join(t.TempDir(), "plain")
		worktreeEditNoError(t, os.MkdirAll(plain, 0o755))
		assert.Error(t, commands.Repair(plain))
		assert.True(t, listsWorktree(t, root, root))
	})
}

func TestMoveWorktree(t *testing.T) {
	t.Run("moves a worktree into a folder that does not exist, with spaces in the path", func(t *testing.T) {
		root, commands := worktreeEditTest(t)
		base := t.TempDir()
		path := addWorktree(t, root, filepath.Join(base, "linked worktree"))
		writeTestFile(t, filepath.Join(path, "uncommitted"), []byte("x\n"), 0o644)

		target := filepath.Join(base, "new parent", "moved worktree")
		worktreeEditNoError(t, commands.Move(path, target))
		_, err := os.Stat(filepath.Join(target, "uncommitted"))
		assert.NoError(t, err)
		assert.True(t, listsWorktree(t, root, target))
	})

	t.Run("removes the parent folders that it created when Git refuses", func(t *testing.T) {
		root, commands := worktreeEditTest(t)
		base := t.TempDir()
		path := addWorktree(t, root, filepath.Join(base, "linked"))
		worktreeEditNoError(t, commands.Lock(path, "usb"))

		target := filepath.Join(base, "missing", "deeper", "moved")
		assert.Error(t, commands.Move(path, target))
		_, err := os.Stat(filepath.Join(base, "missing"))
		assert.True(t, os.IsNotExist(err), "the created folders are removed")
		assert.True(t, listsWorktree(t, root, path))
	})

	t.Run("keeps a parent folder that existed before", func(t *testing.T) {
		root, commands := worktreeEditTest(t)
		base := t.TempDir()
		path := addWorktree(t, root, filepath.Join(base, "linked"))
		worktreeEditNoError(t, commands.Lock(path, "usb"))

		assert.Error(t, commands.Move(path, filepath.Join(base, "moved")))
		_, err := os.Stat(base)
		assert.NoError(t, err)
	})

	t.Run("a worktree with submodules is refused, even when forced", func(t *testing.T) {
		root, commands := worktreeEditTest(t)
		base := t.TempDir()
		path := addWorktree(t, root, filepath.Join(base, "linked"))
		gitDir, ok := commands.GitDirOfWorktree(path)
		worktreeEditTrue(t, ok)
		assert.False(t, HasSubmoduleModules(gitDir))

		worktreeEditNoError(t, os.MkdirAll(filepath.Join(gitDir, "modules", "sub"), 0o755))
		assert.True(t, HasSubmoduleModules(gitDir))
		assert.Error(t, commands.Move(path, filepath.Join(base, "moved")))
		_, err := os.Stat(path)
		assert.NoError(t, err)
	})
}

func TestSamePath(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	worktreeEditNoError(t, os.MkdirAll(real, 0o755))
	link := filepath.Join(base, "link")
	worktreeEditNoError(t, os.Symlink(real, link))

	assert.True(t, SamePath(real, link))
	assert.True(t, SamePath(real, real+string(filepath.Separator)))
	assert.True(t, SamePath(filepath.Join(link, "missing", ".."), real))
	assert.False(t, SamePath(real, filepath.Join(base, "other")))
}

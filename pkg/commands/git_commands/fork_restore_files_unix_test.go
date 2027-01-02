//go:build unix

package git_commands

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

// restoreToRestore commits "new" as dir/file, leaves older and longer content there with the mode
// and, when group is true, a group of ours that new files don't get, and prepares to restore it.
func restoreToRestore(t *testing.T, mode fs.FileMode, group bool) (string, *FileRestore, int) {
	t.Helper()
	root := saveTestRepo(t)
	assert.NoError(t, os.Mkdir(filepath.Join(root, "dir"), 0o755))
	commitTestFile(t, root, "dir/file", "new", 0o644)
	hash := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	target := filepath.Join(root, "dir/file")
	writeTestFile(t, target, []byte("the old and longer content"), 0o644)
	gid := os.Getegid()
	if group {
		groups, err := os.Getgroups()
		assert.NoError(t, err)
		i := slices.IndexFunc(groups, func(other int) bool { return other != gid })
		if i < 0 {
			t.Skip("needs a supplementary group")
		}
		gid = groups[i]
		assert.NoError(t, os.Chown(target, -1, gid))
	}
	assert.NoError(t, os.Chmod(target, mode))
	restore, err := saveTestCommands(t, root).PrepareFileRestore(hash, "dir/file", "dir/file")
	assert.NoError(t, err)
	return root, restore, gid
}

func restoredState(t *testing.T, path string) (uint64, int, fs.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	assert.NoError(t, err)
	stat := info.Sys().(*syscall.Stat_t)
	return stat.Ino, int(stat.Gid), info.Mode() & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid)
}

func TestRestoreFilesKeepsGroup(t *testing.T) {
	for _, s := range []struct {
		name         string
		mode, result fs.FileMode
		readOnly     bool // the file's folder
		fails        bool
	}{
		{name: "shared file", mode: 0o660, result: 0o660},
		{name: "set-id bits go", mode: fs.ModeSetuid | fs.ModeSetgid | 0o750, result: 0o640},
		{name: "our read-only file", mode: 0o444, result: 0o444},
		{name: "in place", mode: 0o660, result: 0o660, readOnly: true},
		{name: "in place, set-id bits and x go", mode: fs.ModeSetuid | fs.ModeSetgid | 0o770, result: 0o660, readOnly: true},
		{name: "in place, read-only file", mode: 0o444, result: 0o444, readOnly: true, fails: true},
	} {
		t.Run(s.name, func(t *testing.T) {
			if s.readOnly && os.Geteuid() == 0 {
				t.Skip("root writes every folder")
			}
			root, restore, group := restoreToRestore(t, s.mode, true)
			dir := filepath.Join(root, "dir")
			inode, _, _ := restoredState(t, filepath.Join(dir, "file"))
			if s.readOnly {
				assert.NoError(t, os.Chmod(dir, 0o555))
				t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			}

			err := restore.Apply()

			expected := "new"
			if s.fails {
				expected = "the old and longer content"
				assert.ErrorIs(t, err, fs.ErrPermission)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, expected, readTestFile(t, root, "dir/file"))
			entries, err := os.ReadDir(dir)
			assert.NoError(t, err)
			assert.Len(t, entries, 1)
			newInode, newGroup, newMode := restoredState(t, filepath.Join(dir, "file"))
			assert.Equal(t, group, newGroup)
			assert.Equal(t, s.result, newMode)
			assert.Equal(t, s.readOnly, inode == newInode, "written in place")
		})
	}
}

func TestRestoreFilesLeavesAnUnchangedFileAlone(t *testing.T) {
	root, restore, _ := restoreToRestore(t, 0o644, false)
	assert.NoError(t, restore.Apply())
	target := filepath.Join(root, "dir/file")
	assert.NoError(t, os.Chmod(target, fs.ModeSetgid|0o644))
	inode, _, _ := restoredState(t, target)
	again, err := restore.commands.PrepareFileRestore(restore.source, "dir/file", "dir/file")
	assert.NoError(t, err)
	assert.NoError(t, again.Apply())
	newInode, _, mode := restoredState(t, target)
	assert.Equal(t, inode, newInode)
	assert.Equal(t, fs.ModeSetgid|0o644, mode)
}

func TestRestoreFilesWriteInPlaceChecksAgain(t *testing.T) {
	for _, s := range []struct {
		name   string
		change func(t *testing.T, target string)
		found  string
	}{
		{"content", func(t *testing.T, target string) {
			t.Helper()
			writeTestFile(t, target, []byte("changed meanwhile"), 0o644)
		}, "changed meanwhile"},
		{"another file with the same content", func(t *testing.T, target string) {
			t.Helper()
			writeTestFile(t, target+".other", []byte("the old and longer content"), 0o644)
			assert.NoError(t, os.Rename(target+".other", target))
		}, "the old and longer content"},
		{"a link to it", func(t *testing.T, target string) {
			t.Helper()
			assert.NoError(t, os.Rename(target, target+".moved"))
			assert.NoError(t, os.Symlink("file.moved", target))
		}, "the old and longer content"},
	} {
		t.Run(s.name, func(t *testing.T) {
			root, restore, _ := restoreToRestore(t, 0o644, false)
			target := filepath.Join(root, "dir/file")
			worktree, err := os.OpenRoot(root)
			assert.NoError(t, err)
			defer worktree.Close()
			compared, err := worktree.Lstat("dir/file")
			assert.NoError(t, err)
			s.change(t, target)

			assert.Error(t, restore.writeInPlace(worktree, compared, 0o644))

			assert.Equal(t, s.found, readTestFile(t, root, "dir/file"))
		})
	}
}

// An unstaged change of the executable bit is a change that a replace loses, even when the text is the index's.
func TestRestoreFilesUnstagedExecutableBitIsLost(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "file", "same\n", 0o644)
	hash := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	assert.NoError(t, os.Chmod(filepath.Join(root, "file"), 0o755))
	restore, err := saveTestCommands(t, root).PrepareFileRestore(hash, "file", "file")
	assert.NoError(t, err)
	assert.Equal(t, RestoreReplace, restore.Action)
	assert.True(t, restore.UnstagedLost)
}

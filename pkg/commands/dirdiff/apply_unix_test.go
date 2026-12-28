//go:build unix

package dirdiff

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

// otherGroup is a group of ours that new files don't get.
func otherGroup(t *testing.T) int {
	t.Helper()
	groups, err := os.Getgroups()
	must(t, err)
	i := slices.IndexFunc(groups, func(group int) bool { return group != os.Getegid() })
	if i < 0 {
		t.Skip("needs a supplementary group")
	}
	return groups[i]
}

func inodeAndGroup(t *testing.T, path string) (uint64, int, fs.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	must(t, err)
	stat := info.Sys().(*syscall.Stat_t)
	return stat.Ino, int(stat.Gid), info.Mode() & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid)
}

// A copy of "new" over a longer file of another group with the mode, in a directory that
// is then writable or not.
func TestApplyKeepsGroupAndMode(t *testing.T) {
	const old = "the old and longer content"
	for _, s := range []struct {
		name     string
		mode     fs.FileMode
		readOnly bool // the destination's directory
		fails    bool
	}{
		{name: "shared file", mode: 0o660},
		{name: "setgid", mode: fs.ModeSetgid | 0o770},
		{name: "setuid", mode: fs.ModeSetuid | 0o750},
		{name: "our read-only file", mode: 0o444},
		{name: "in place", mode: 0o660, readOnly: true},
		{name: "in place with set-id bits", mode: fs.ModeSetuid | fs.ModeSetgid | 0o770, readOnly: true},
		{name: "in place, read-only file", mode: 0o444, readOnly: true, fails: true},
	} {
		t.Run(s.name, func(t *testing.T) {
			if s.readOnly && os.Geteuid() == 0 {
				t.Skip("root writes every directory")
			}
			group := otherGroup(t)
			roots := [2]string{t.TempDir(), t.TempDir()}
			tree(t, roots[0], map[string]string{"f": "new"})
			tree(t, roots[1], map[string]string{"f": old})
			target := filepath.Join(roots[1], "f")
			must(t, os.Chown(target, -1, group))
			must(t, os.Chmod(target, s.mode))
			inode, _, _ := inodeAndGroup(t, target)
			if s.readOnly {
				must(t, os.Chmod(roots[1], 0o555))
				t.Cleanup(func() { _ = os.Chmod(roots[1], 0o755) })
			}

			report := Prepare(roots, []string{"f"}, Change{Side: 1}).Apply()

			expected := "new"
			if s.fails {
				expected = old
				assert.ErrorIs(t, report.First, fs.ErrPermission)
			} else {
				assert.Equal(t, Report{Done: 1}, report)
			}
			found := contents(t, roots[1])
			delete(found, "")
			assert.Equal(t, map[string]string{"f": expected}, found)
			newInode, newGroup, newMode := inodeAndGroup(t, target)
			assert.Equal(t, group, newGroup)
			assert.Equal(t, s.mode, newMode)
			assert.Equal(t, s.readOnly, inode == newInode, "written in place")
		})
	}
}

func TestWriteInPlaceChecksAgain(t *testing.T) {
	for side, name := range []string{"source", "destination"} {
		t.Run(name, func(t *testing.T) {
			roots := [2]string{t.TempDir(), t.TempDir()}
			tree(t, roots[0], map[string]string{"f": "new"})
			tree(t, roots[1], map[string]string{"f": "old"})
			plan := Prepare(roots, []string{"f"}, Change{Side: 1})
			content, err := os.Open(filepath.Join(roots[0], "f"))
			must(t, err)
			defer content.Close()
			must(t, os.WriteFile(filepath.Join(roots[side], "f"), []byte("changed meanwhile"), 0o644))

			assert.ErrorIs(t, plan.writeInPlace(plan.Files[0], content), ErrChanged)

			data, err := os.ReadFile(filepath.Join(roots[1], "f"))
			must(t, err)
			assert.Equal(t, []string{"old", "changed meanwhile"}[side], string(data))
		})
	}
}

// Not parallel: it sets the umask of the process.
func TestApplyNewItemsInSetgidDirectory(t *testing.T) {
	group := otherGroup(t)
	old := syscall.Umask(0o002)
	defer syscall.Umask(old)
	roots := [2]string{t.TempDir(), t.TempDir()}
	tree(t, roots[0], map[string]string{"dir/f": "new"})
	must(t, os.Chmod(filepath.Join(roots[0], "dir"), 0o775))
	must(t, os.Chmod(filepath.Join(roots[0], "dir/f"), 0o640))
	must(t, os.Chown(roots[1], -1, group))
	must(t, os.Chmod(roots[1], fs.ModeSetgid|0o775))

	assert.Equal(t, Report{Done: 1}, Prepare(roots, []string{"dir/f"}, Change{Side: 1}).Apply())

	for path, mode := range map[string]fs.FileMode{"dir": fs.ModeSetgid | 0o775, "dir/f": 0o640} {
		_, newGroup, newMode := inodeAndGroup(t, filepath.Join(roots[1], path))
		assert.Equal(t, group, newGroup, path)
		assert.Equal(t, mode, newMode, path)
	}
}

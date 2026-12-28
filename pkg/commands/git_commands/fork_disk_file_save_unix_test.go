//go:build unix

package git_commands

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSaveDiskFileKeepsSetIDBits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	mode := fs.ModeSetuid | fs.ModeSetgid | 0o770
	assert.NoError(t, os.WriteFile(path, []byte("one, and longer"), 0o600))
	assert.NoError(t, os.Chmod(path, mode))

	_, err := SaveDiskFile(path, SideContent{Exists: true, Text: "two"}, SideContent{Exists: true, Text: "one, and longer"}, "100644", false)
	assert.NoError(t, err)

	content, err := os.ReadFile(path)
	assert.NoError(t, err)
	assert.Equal(t, "two", string(content))
	info, err := os.Stat(path)
	assert.NoError(t, err)
	assert.Equal(t, mode, info.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid))
}

// Not parallel: it sets the umask of the process.
func TestSaveDiskFileCreatesUnderTheUmask(t *testing.T) {
	groups, err := os.Getgroups()
	assert.NoError(t, err)
	i := slices.IndexFunc(groups, func(group int) bool { return group != os.Getegid() })
	if i < 0 {
		t.Skip("needs a supplementary group")
	}
	old := syscall.Umask(0o002)
	defer syscall.Umask(old)
	dir := t.TempDir()
	assert.NoError(t, os.Chown(dir, -1, groups[i]))
	assert.NoError(t, os.Chmod(dir, fs.ModeSetgid|0o775))

	for name, gitMode := range map[string]string{"new/f": "100644", "new/run": "100755"} {
		_, err := SaveDiskFile(filepath.Join(dir, name), SideContent{Exists: true, Text: "x"}, SideContent{}, gitMode, false)
		assert.NoError(t, err)
	}

	for name, mode := range map[string]fs.FileMode{"new": fs.ModeDir | fs.ModeSetgid | 0o775, "new/f": 0o664, "new/run": 0o775} {
		info, err := os.Stat(filepath.Join(dir, name))
		assert.NoError(t, err)
		assert.Equal(t, mode, info.Mode(), name)
		assert.Equal(t, groups[i], int(info.Sys().(*syscall.Stat_t).Gid), name)
	}
}

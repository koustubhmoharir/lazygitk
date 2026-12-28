package git_commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSaveDiskFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "script")
	link := filepath.Join(dir, "link")
	assert.NoError(t, os.WriteFile(path, []byte("one\r\n"), 0o700))
	assert.NoError(t, os.Symlink(path, link))
	read := func() string {
		content, err := os.ReadFile(path)
		assert.NoError(t, err)
		return string(content)
	}
	side := func(text string) SideContent { return SideContent{Exists: true, Text: text} }

	// The link is written through, and the file keeps its mode.
	state, err := SaveDiskFile(link, side("two\r\n"), side("one\r\n"), "100644", false)
	assert.NoError(t, err)
	assert.Equal(t, side("two\r\n"), state)
	assert.Equal(t, "two\r\n", read())
	info, err := os.Lstat(link)
	assert.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
	info, err = os.Stat(path)
	assert.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())

	// A file changed on disk since it was loaded is written only when overwriting.
	state, err = SaveDiskFile(path, side("three"), side("one\r\n"), "100644", false)
	assert.ErrorIs(t, err, ErrSideChanged)
	assert.Equal(t, side("two\r\n"), state)
	assert.Equal(t, "two\r\n", read())
	_, err = SaveDiskFile(path, side("three"), side("one\r\n"), "100644", true)
	assert.NoError(t, err)
	assert.Equal(t, "three", read())

	// So is one that was removed, which then takes the mode asked for.
	assert.NoError(t, os.Remove(path))
	_, err = SaveDiskFile(path, side("four"), side("three"), "100755", false)
	assert.ErrorIs(t, err, ErrSideChanged)
	_, err = SaveDiskFile(path, side("four"), side("three"), "100755", true)
	assert.NoError(t, err)
	assert.Equal(t, "four", read())

	// A directory is never written.
	_, err = SaveDiskFile(dir, side("x"), SideContent{}, "100644", true)
	assert.Error(t, err)

	// In place, a link is not written through.
	assert.NoError(t, os.Remove(path))
	assert.NoError(t, os.WriteFile(path, []byte("four"), 0o644))
	_, err = SaveDiskFileInPlace(link, side("five"), side("four"), "100644", false)
	assert.ErrorIs(t, err, ErrSideChanged)
	_, err = SaveDiskFileInPlace(link, side("five"), side("four"), "100644", true)
	assert.Error(t, err)
	assert.Equal(t, "four", read())
}

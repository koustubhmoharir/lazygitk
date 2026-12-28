package controllers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// An entry of a compared directory is a file the view can edit only when it is a file of its own,
// or one that can be created, inside the directory.
func TestStatDirEntry(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	assert.NoError(t, os.WriteFile(filepath.Join(root, "file"), nil, 0o644))
	assert.NoError(t, os.WriteFile(filepath.Join(outside, "f"), nil, 0o644))
	assert.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))

	for path, mode := range map[string]string{
		"file":          "100644",
		"missing/below": "",
		"link":          "120000",
		// Below a link and below a file, nothing can be created.
		"link/f":     "other",
		"file/below": "other",
		// The rows can't state it.
		"new\nline": "other",
	} {
		stat, err := statDirEntry(types.FileRevision{Root: root, Path: filepath.Join(root, path)})

		assert.NoError(t, err)
		assert.Equal(t, mode, stat.Mode, path)
		assert.Equal(t, mode != "", stat.Exists, path)
	}
}

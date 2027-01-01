package helpers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMoveTargetFree(t *testing.T) {
	base := t.TempDir()
	folder := filepath.Join(base, "folder")
	assert.NoError(t, os.Mkdir(folder, 0o755))
	file := filepath.Join(base, "file")
	assert.NoError(t, os.WriteFile(file, []byte("x"), 0o644))
	link := filepath.Join(base, "dangling")
	assert.NoError(t, os.Symlink(filepath.Join(base, "nowhere"), link))

	assert.True(t, moveTargetFree(filepath.Join(base, "new", "moved")))
	assert.False(t, moveTargetFree(folder))
	assert.False(t, moveTargetFree(file))
	assert.False(t, moveTargetFree(link))
}

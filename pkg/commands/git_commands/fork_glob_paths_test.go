package git_commands

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGlobSelectionUsesLiteralPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("wildcards are invalid in Windows filenames")
	}
	root := saveTestRepo(t)
	const visible = "file*.go"
	const hidden = "file2.go"
	for _, path := range []string{visible, hidden} {
		commitTestFile(t, root, path, "base\n", 0o644)
	}
	for _, path := range []string{visible, hidden} {
		writeTestFile(t, filepath.Join(root, path), []byte("edit\n"), 0o644)
	}
	tree := saveTestCommands(t, root)
	assert.NoError(t, tree.StageFiles([]string{visible}, nil))
	assert.Equal(t, "edit\n", gitIndexBlob(t, root, visible))
	assert.Equal(t, "base\n", gitIndexBlob(t, root, hidden))
	gitTest(t, root, "add", hidden)
	assert.NoError(t, tree.UnstageTrackedFiles([]string{visible}))
	assert.Equal(t, "edit\n", gitIndexBlob(t, root, hidden))
	assert.Equal(t, "base\n", gitIndexBlob(t, root, visible))
	writeTestFile(t, filepath.Join(root, hidden), []byte("keep\n"), 0o644)
	assert.NoError(t, runGitCmdOnPaths("checkout", []string{visible}, tree.cmd))
	assert.Equal(t, "base\n", readTestFile(t, root, visible))
	assert.Equal(t, "keep\n", readTestFile(t, root, hidden))
}

package git_commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRestoreFilesPreservesIndexAndRejectsStaleWorkingFile(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "file", "committed\n", 0o644)
	hash := gitTest(t, root, "rev-parse", "HEAD")
	hash = strings.TrimSpace(hash)
	writeTestFile(t, filepath.Join(root, "file"), []byte("staged\n"), 0o644)
	gitTest(t, root, "add", "file")
	commands := saveTestCommands(t, root)
	restore, err := commands.PrepareFileRestore(hash, "file", "file")
	assert.NoError(t, err)
	writeTestFile(t, filepath.Join(root, "file"), []byte("changed\n"), 0o644)
	assert.ErrorIs(t, restore.Apply(), ErrSideChanged)
	restore, err = commands.PrepareFileRestore(hash, "file", "file")
	assert.NoError(t, err)
	assert.NoError(t, restore.Apply())
	assert.Equal(t, "committed\n", readTestFile(t, root, "file"))
	assert.Equal(t, "staged\n", gitIndexBlob(t, root, "file"))
	_, err = os.Stat(filepath.Join(root, "file"))
	assert.NoError(t, err)
}

func TestRestoreFilesBinaryDeletionAndUntrackedCollision(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "data", "payload\x00bytes\n", 0o644)
	hash := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	commands := saveTestCommands(t, root)
	restore, err := commands.PrepareFileRestore(hash, "data", "dir/copy")
	if err := err; err != nil {
		t.Fatal(err)
	}
	if err := restore.Apply(); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, "payload\x00bytes\n", readTestFile(t, root, "dir/copy"))
	_, err = commands.PrepareFileRestore(hash, "data", "dir/copy")
	assert.ErrorContains(t, err, "untracked")
	gitTest(t, root, "add", "dir/copy")
	restore, err = commands.PrepareFileRestore(hash, "dir/copy", "dir/copy")
	if err := err; err != nil {
		t.Fatal(err)
	}
	assert.Contains(t, restore.Description, "Delete")
	if err := restore.Apply(); err != nil {
		t.Fatal(err)
	}
	assert.NoFileExists(t, filepath.Join(root, "dir/copy"))
	assert.Equal(t, "payload\x00bytes\n", gitIndexBlob(t, root, "dir/copy"))
	for _, path := range []string{"../outside", ".git/config", "dir/../config", "."} {
		_, err = commands.PrepareFileRestore(hash, "data", path)
		assert.ErrorContains(t, err, "invalid restore path")
	}
}

func TestRestoreFilesStaleIndex(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "file", "first", 0o644)
	commands := saveTestCommands(t, root)
	writeTestFile(t, filepath.Join(root, "file"), []byte("second"), 0o644)
	restore, err := commands.PrepareFileRestore(ComparisonIndex, "file", "file")
	if err := err; err != nil {
		t.Fatal(err)
	}
	gitTest(t, root, "add", "file")
	assert.ErrorIs(t, restore.Apply(), ErrSideChanged)
	assert.Equal(t, "second", readTestFile(t, root, "file"))
}

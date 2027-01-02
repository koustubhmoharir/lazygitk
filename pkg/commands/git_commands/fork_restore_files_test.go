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
	assert.Equal(t, RestoreDelete, restore.Action)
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

func TestRestoreFilesActionsAndUnstagedLoss(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "file", "committed\n", 0o644)
	hash := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	commands := saveTestCommands(t, root)
	prepare := func(sourcePath, destination string) *FileRestore {
		t.Helper()
		restore, err := commands.PrepareFileRestore(hash, sourcePath, destination)
		if err != nil {
			t.Fatal(err)
		}
		return restore
	}

	// Unstaged text that the restore replaces.
	writeTestFile(t, filepath.Join(root, "file"), []byte("unstaged\n"), 0o644)
	restore := prepare("file", "file")
	assert.Equal(t, RestoreReplace, restore.Action)
	assert.True(t, restore.UnstagedLost)

	// Staged text only: the working file is the index's, which the restore keeps.
	writeTestFile(t, filepath.Join(root, "file"), []byte("staged\n"), 0o644)
	gitTest(t, root, "add", "file")
	restore = prepare("file", "file")
	assert.False(t, restore.UnstagedLost)
	assert.NoError(t, restore.Apply())
	assert.Equal(t, "committed\n", readTestFile(t, root, "file"))
	assert.Equal(t, "staged\n", gitIndexBlob(t, root, "file"))

	// A file that is only in the index is deleted by a restore from the commit, and its unstaged text is lost.
	writeTestFile(t, filepath.Join(root, "added"), []byte("added\n"), 0o644)
	gitTest(t, root, "add", "added")
	writeTestFile(t, filepath.Join(root, "added"), []byte("changed\n"), 0o644)
	restore = prepare("added", "added")
	assert.Equal(t, RestoreDelete, restore.Action)
	assert.True(t, restore.UnstagedLost)

	// Without unstaged changes, nothing is lost.
	writeTestFile(t, filepath.Join(root, "added"), []byte("added\n"), 0o644)
	restore = prepare("added", "added")
	assert.Equal(t, RestoreDelete, restore.Action)
	assert.False(t, restore.UnstagedLost)

	// A file that the working tree doesn't have is created, and a file that neither has is absent.
	restore = prepare("file", "created")
	assert.Equal(t, RestoreCreate, restore.Action)
	assert.Equal(t, "file", restore.SourcePath)
	assert.Equal(t, "created", restore.Destination)
	assert.False(t, restore.UnstagedLost)
	restore = prepare("absent", "absent")
	assert.Equal(t, RestoreAbsent, restore.Action)
	assert.False(t, restore.UnstagedLost)
}

// What git doesn't see as a change is no unstaged change, and neither is one that the restore keeps.
func TestRestoreFilesWithoutLoss(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "file", "committed\n", 0o644)
	first := strings.TrimSpace(gitTest(t, root, "rev-parse", "HEAD"))
	commitTestFile(t, root, "file", "second\n", 0o644)
	commands := saveTestCommands(t, root)

	gitTest(t, root, "config", "core.autocrlf", "true")
	writeTestFile(t, filepath.Join(root, "file"), []byte("second\n"), 0o644)
	restore, err := commands.PrepareFileRestore(first, "file", "file")
	assert.NoError(t, err)
	assert.False(t, restore.UnstagedLost)

	gitTest(t, root, "config", "core.autocrlf", "false")
	writeTestFile(t, filepath.Join(root, "file"), []byte("committed\n"), 0o644)
	restore, err = commands.PrepareFileRestore(first, "file", "file")
	assert.NoError(t, err)
	assert.False(t, restore.UnstagedLost)
}

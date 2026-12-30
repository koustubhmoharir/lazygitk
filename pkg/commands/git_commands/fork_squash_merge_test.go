package git_commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// squashConflictRepo returns a repo whose squash of topic into main stops at a
// conflict in f. The file other is untouched by the squash.
func squashConflictRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	gitTest(t, root, "init", "-q", "-b", "main")
	gitTest(t, root, "config", "user.name", "Test")
	gitTest(t, root, "config", "user.email", "test@example.invalid")
	writeTestFile(t, filepath.Join(root, "f"), []byte("base\n"), 0o600)
	writeTestFile(t, filepath.Join(root, "other"), []byte("base\n"), 0o600)
	gitTest(t, root, "add", "f", "other")
	gitTest(t, root, "commit", "-qm", "base")
	gitTest(t, root, "checkout", "-q", "-b", "topic")
	writeTestFile(t, filepath.Join(root, "f"), []byte("topic\n"), 0o600)
	gitTest(t, root, "commit", "-qam", "topic")
	gitTest(t, root, "checkout", "-q", "main")
	writeTestFile(t, filepath.Join(root, "f"), []byte("main\n"), 0o600)
	gitTest(t, root, "commit", "-qam", "main")
	gitStopsOnConflict(t, root, "merge", "--squash", "topic")
	return root
}

// abortSquashMerge runs the abort that the check allows, returning the error
// of the check or of Git.
func abortSquashMerge(t *testing.T, root string) error {
	t.Helper()
	cmd, err := pausedSequenceStatus(t, root).SquashMergeAbortCommand()
	if err != nil {
		return err
	}
	return cmd.Run()
}

func TestSquashMergeStoppedAtConflictsCheck(t *testing.T) {
	t.Run("a squash stopped at conflicts is found", func(t *testing.T) {
		root := squashConflictRepo(t)
		stopped, err := pausedSequenceStatus(t, root).IsSquashMergeStoppedAtConflicts()
		assert.NoError(t, err)
		assert.True(t, stopped)
	})

	t.Run("a squash that merged cleanly is not stopped", func(t *testing.T) {
		root := t.TempDir()
		gitTest(t, root, "init", "-q", "-b", "main")
		gitTest(t, root, "config", "user.name", "Test")
		gitTest(t, root, "config", "user.email", "test@example.invalid")
		writeTestFile(t, filepath.Join(root, "f"), []byte("base\n"), 0o600)
		gitTest(t, root, "add", "f")
		gitTest(t, root, "commit", "-qm", "base")
		gitTest(t, root, "checkout", "-q", "-b", "topic")
		writeTestFile(t, filepath.Join(root, "new"), []byte("topic\n"), 0o600)
		gitTest(t, root, "add", "new")
		gitTest(t, root, "commit", "-qm", "topic")
		gitTest(t, root, "checkout", "-q", "main")
		gitTest(t, root, "merge", "--squash", "topic")
		// SQUASH_MSG exists after a clean squash, but nothing is unmerged.
		assert.FileExists(t, filepath.Join(root, ".git", "SQUASH_MSG"))
		stopped, err := pausedSequenceStatus(t, root).IsSquashMergeStoppedAtConflicts()
		assert.NoError(t, err)
		assert.False(t, stopped)
	})

	t.Run("no SQUASH_MSG is not stopped", func(t *testing.T) {
		root := squashConflictRepo(t)
		assert.NoError(t, os.Remove(filepath.Join(root, ".git", "SQUASH_MSG")))
		stopped, err := pausedSequenceStatus(t, root).IsSquashMergeStoppedAtConflicts()
		assert.NoError(t, err)
		assert.False(t, stopped)
		assert.ErrorIs(t, abortSquashMerge(t, root), ErrSquashMergeNotStopped)
		assert.NotEmpty(t, gitTest(t, root, "ls-files", "-u"))
	})

	t.Run("a real merge in progress is not a squash stop", func(t *testing.T) {
		root := squashConflictRepo(t)
		gitTest(t, root, "reset", "-q", "--merge")
		gitTest(t, root, "checkout", "-q", "-B", "other-merge", "main")
		gitStopsOnConflict(t, root, "merge", "--no-edit", "topic")
		// A SQUASH_MSG left beside a real merge must not make the squash abort.
		writeTestFile(t, filepath.Join(root, ".git", "SQUASH_MSG"), []byte("left over\n"), 0o600)
		stopped, err := pausedSequenceStatus(t, root).IsSquashMergeStoppedAtConflicts()
		assert.NoError(t, err)
		assert.False(t, stopped)
		assert.ErrorIs(t, abortSquashMerge(t, root), ErrSquashMergeNotStopped)
		assert.FileExists(t, filepath.Join(root, ".git", "MERGE_HEAD"))
	})
}

func TestSquashMergeAbort(t *testing.T) {
	t.Run("restores the conflicted files and removes SQUASH_MSG", func(t *testing.T) {
		root := squashConflictRepo(t)
		head := gitTest(t, root, "rev-parse", "HEAD")
		assert.NoError(t, abortSquashMerge(t, root))
		assert.Equal(t, head, gitTest(t, root, "rev-parse", "HEAD"))
		assert.Equal(t, "main\n", string(mustRead(t, filepath.Join(root, "f"))))
		assert.Empty(t, gitTest(t, root, "ls-files", "-u"))
		assert.Empty(t, gitTest(t, root, "diff", "--cached", "--name-only"))
		assert.NoFileExists(t, filepath.Join(root, ".git", "SQUASH_MSG"))
		stopped, err := pausedSequenceStatus(t, root).IsSquashMergeStoppedAtConflicts()
		assert.NoError(t, err)
		assert.False(t, stopped)
	})

	t.Run("keeps unstaged changes in untouched files and untracked files", func(t *testing.T) {
		root := squashConflictRepo(t)
		writeTestFile(t, filepath.Join(root, "other"), []byte("unstaged\n"), 0o600)
		writeTestFile(t, filepath.Join(root, "untracked"), []byte("keep\n"), 0o600)
		assert.NoError(t, abortSquashMerge(t, root))
		assert.Equal(t, "unstaged\n", string(mustRead(t, filepath.Join(root, "other"))))
		assert.Equal(t, "keep\n", string(mustRead(t, filepath.Join(root, "untracked"))))
		assert.Equal(t, "main\n", string(mustRead(t, filepath.Join(root, "f"))))
	})

	t.Run("a file staged and edited again fails and changes nothing", func(t *testing.T) {
		root := squashConflictRepo(t)
		writeTestFile(t, filepath.Join(root, "other"), []byte("staged\n"), 0o600)
		gitTest(t, root, "add", "other")
		writeTestFile(t, filepath.Join(root, "other"), []byte("edited again\n"), 0o600)
		unmergedBefore := gitTest(t, root, "ls-files", "-u")
		err := abortSquashMerge(t, root)
		if assert.Error(t, err) {
			assert.Contains(t, err.Error(), "not uptodate")
		}
		assert.FileExists(t, filepath.Join(root, ".git", "SQUASH_MSG"))
		assert.Equal(t, unmergedBefore, gitTest(t, root, "ls-files", "-u"))
		assert.Equal(t, "edited again\n", string(mustRead(t, filepath.Join(root, "other"))))
		assert.Contains(t, gitTest(t, root, "diff", "--cached", "--name-only"), "other")
		assert.Contains(t, string(mustRead(t, filepath.Join(root, "f"))), "<<<<<<<")
	})
}

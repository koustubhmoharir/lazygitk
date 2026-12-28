package git_commands

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/oscommands"
	"github.com/jesseduffield/lazygit/pkg/common"
	"github.com/stretchr/testify/assert"
)

func TestSaveIndexSideWithFakeRunner(t *testing.T) {
	loaded := TreeEntry{Path: "f.txt", Mode: "100644", Type: "blob", Object: "1111", Size: 3}
	lsFiles := inRepo("--literal-pathspecs", "ls-files", "--stage", "-z", "--", "f.txt")

	t.Run("a changed entry is refused and nothing is written", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t).
			ExpectArgs(lsFiles, "100644 2222 0\tf.txt\x00", nil).
			ExpectGitArgs([]string{"cat-file", "-s", "2222"}, "3\n", nil)
		commands := buildWorkingTreeCommands(commonDeps{runner: runner, repoPaths: MockRepoPaths("/repo")})

		entry, err := commands.SaveIndexSide("f.txt", SideContent{Exists: true, Text: "new\n"}, loaded, "100644", false)

		assert.True(t, errors.Is(err, ErrSideChanged))
		assert.Equal(t, "2222", entry.Object, "the entry as it is now is returned")
		runner.CheckForMissingCalls()
	})

	t.Run("removing an entry removes it from the index", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t).
			ExpectArgs(lsFiles, "100644 1111 0\tf.txt\x00", nil).
			ExpectGitArgs([]string{"cat-file", "-s", "1111"}, "3\n", nil).
			ExpectArgs(inRepo("update-index", "--force-remove", "--", "f.txt"), "", nil)
		commands := buildWorkingTreeCommands(commonDeps{runner: runner, repoPaths: MockRepoPaths("/repo")})

		entry, err := commands.SaveIndexSide("f.txt", SideContent{}, loaded, "100644", false)

		assert.NoError(t, err)
		assert.Equal(t, TreeEntry{}, entry)
		runner.CheckForMissingCalls()
	})

	t.Run("overwriting skips the check and keeps the entry's mode", func(t *testing.T) {
		runner := oscommands.NewFakeRunner(t).
			ExpectArgs(lsFiles, "100644 2222 0\tf.txt\x00", nil).
			ExpectGitArgs([]string{"cat-file", "-s", "2222"}, "3\n", nil).
			ExpectArgs(inRepo("hash-object", "-w", "--stdin", "--path=f.txt"), "3333\n", nil).
			ExpectArgs(inRepo("update-index", "--add", "--cacheinfo", "100644,3333,f.txt"), "", nil).
			ExpectArgs(lsFiles, "100644 3333 0\tf.txt\x00", nil).
			ExpectGitArgs([]string{"cat-file", "-s", "3333"}, "4\n", nil)
		commands := buildWorkingTreeCommands(commonDeps{runner: runner, repoPaths: MockRepoPaths("/repo")})

		entry, err := commands.SaveIndexSide("f.txt", SideContent{Exists: true, Text: "new\n"}, loaded, "100755", true)

		assert.NoError(t, err)
		assert.Equal(t, TreeEntry{Path: "f.txt", Mode: "100644", Type: "blob", Object: "3333", Size: 4}, entry)
		runner.CheckForMissingCalls()
	})
}

// inRepo returns the arguments of a git command run in the repository at /repo, as the
// commands that set a working directory build them.
func inRepo(args ...string) []string {
	return append([]string{"git", "-C", "/repo"}, args...)
}

// saveTestRepo returns a new repository with a user, for the tests that write to it.
func saveTestRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	gitTest(t, root, "init", "-q", "-b", "main")
	gitTest(t, root, "config", "user.name", "Test")
	gitTest(t, root, "config", "user.email", "test@example.invalid")
	return root
}

// saveTestCommands returns the working tree commands of the repository at root.
func saveTestCommands(t *testing.T, root string) *WorkingTreeCommands {
	t.Helper()
	osCommand := oscommands.NewDummyOSCommand()
	gitCommon := NewGitCommon(common.NewDummyCommon(), nil, rootedTestBuilder{inner: osCommand.Cmd, root: root}, osCommand, MockRepoPaths(root), nil, nil)
	return NewWorkingTreeCommands(gitCommon, nil, nil)
}

// gitIndexBlob returns the content that the index holds for path, exactly as stored.
func gitIndexBlob(t *testing.T, root string, path string) string {
	t.Helper()
	output, err := exec.Command("git", "-C", root, "cat-file", "-p", ":"+path).Output()
	if err != nil {
		t.Fatalf("reading the index entry of %q: %v", path, err)
	}
	return string(output)
}

// gitStageLine returns the index's stage listing of path, or "" when the index has no entry.
func gitStageLine(t *testing.T, root string, path string) string {
	t.Helper()
	return gitTest(t, root, "ls-files", "--stage", "--", path)
}

// readTestFile returns the content of the file at path under root, exactly as on disk.
func readTestFile(t *testing.T, root string, path string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// commitTestFile writes the file and commits it, with the mode.
func commitTestFile(t *testing.T, root string, path string, content string, mode os.FileMode) {
	t.Helper()
	writeTestFile(t, filepath.Join(root, path), []byte(content), mode)
	gitTest(t, root, "add", "--", path)
	gitTest(t, root, "commit", "-qm", "add "+path)
}

func TestSaveIndexSideLeavesTheWorkingFileAlone(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "f.txt", "one\n", 0o644)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("two\n"), 0o644)
	commands := saveTestCommands(t, root)
	loaded, err := commands.IndexEntry("f.txt")
	assert.NoError(t, err)

	entry, err := commands.SaveIndexSide("f.txt", SideContent{Exists: true, Text: "three\n"}, loaded, "100644", false)

	assert.NoError(t, err)
	assert.Equal(t, "f.txt", entry.Path)
	assert.Equal(t, "three\n", gitIndexBlob(t, root, "f.txt"))
	assert.Equal(t, "two\n", readTestFile(t, root, "f.txt"))
}

func TestSaveWorkingFileSideLeavesTheIndexAlone(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "f.txt", "one\n", 0o644)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("two\n"), 0o644)
	commands := saveTestCommands(t, root)

	state, err := commands.SaveWorkingFileSide("f.txt", SideContent{Exists: true, Text: "three\n"}, SideContent{Exists: true, Text: "two\n"}, "100644", false)

	assert.NoError(t, err)
	assert.Equal(t, SideContent{Exists: true, Text: "three\n"}, state)
	assert.Equal(t, "three\n", readTestFile(t, root, "f.txt"))
	assert.Equal(t, "one\n", gitIndexBlob(t, root, "f.txt"))
}

func TestSaveSidesRefuseAChangedStateUnlessOverwriting(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "f.txt", "one\n", 0o644)
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("two\n"), 0o644)
	commands := saveTestCommands(t, root)
	loadedEntry, err := commands.IndexEntry("f.txt")
	assert.NoError(t, err)
	loadedWorking := SideContent{Exists: true, Text: "two\n"}

	// The index changes elsewhere: the entry is refused and the index keeps the other change.
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("elsewhere\n"), 0o644)
	gitTest(t, root, "add", "--", "f.txt")
	entry, err := commands.SaveIndexSide("f.txt", SideContent{Exists: true, Text: "mine\n"}, loadedEntry, "100644", false)
	assert.True(t, errors.Is(err, ErrSideChanged))
	assert.Equal(t, "elsewhere\n", gitIndexBlob(t, root, "f.txt"))
	assert.NotEqual(t, loadedEntry.Object, entry.Object, "the entry as it is now is returned")

	_, err = commands.SaveIndexSide("f.txt", SideContent{Exists: true, Text: "mine\n"}, loadedEntry, "100644", true)
	assert.NoError(t, err)
	assert.Equal(t, "mine\n", gitIndexBlob(t, root, "f.txt"))

	// The working file changes elsewhere: it is refused, and overwriting writes it.
	writeTestFile(t, filepath.Join(root, "f.txt"), []byte("changed\n"), 0o644)
	_, err = commands.SaveWorkingFileSide("f.txt", SideContent{Exists: true, Text: "mine\n"}, loadedWorking, "100644", false)
	assert.True(t, errors.Is(err, ErrSideChanged))
	assert.Equal(t, "changed\n", readTestFile(t, root, "f.txt"))

	_, err = commands.SaveWorkingFileSide("f.txt", SideContent{Exists: true, Text: "mine\n"}, loadedWorking, "100644", true)
	assert.NoError(t, err)
	assert.Equal(t, "mine\n", readTestFile(t, root, "f.txt"))
}

func TestSaveWorkingFileSideRefusesWhatIsNotARegularFile(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "f.txt", "one\n", 0o644)
	commitTestFile(t, root, "other.txt", "other\n", 0o644)
	// The file is replaced by a symlink to another file, which the save must not follow.
	if err := os.Remove(filepath.Join(root, "f.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other.txt", filepath.Join(root, "f.txt")); err != nil {
		t.Fatal(err)
	}
	commands := saveTestCommands(t, root)
	loaded := SideContent{Exists: true, Text: "one\n"}

	_, err := commands.SaveWorkingFileSide("f.txt", SideContent{Exists: true, Text: "mine\n"}, loaded, "100644", false)
	assert.True(t, errors.Is(err, ErrSideChanged))

	_, err = commands.SaveWorkingFileSide("f.txt", SideContent{Exists: true, Text: "mine\n"}, loaded, "100644", true)
	assert.Error(t, err)
	assert.False(t, errors.Is(err, ErrSideChanged))
	assert.Equal(t, "other\n", readTestFile(t, root, "other.txt"))
}

func TestSaveIndexSideStoresLineEndingsAsGitDoes(t *testing.T) {
	root := saveTestRepo(t)
	gitTest(t, root, "config", "core.autocrlf", "true")
	commands := saveTestCommands(t, root)

	entry, err := commands.SaveIndexSide("crlf.txt", SideContent{Exists: true, Text: "a\r\nb\r\n"}, TreeEntry{}, "100644", false)

	assert.NoError(t, err)
	assert.Equal(t, "crlf.txt", entry.Path)
	assert.Equal(t, "a\nb\n", gitIndexBlob(t, root, "crlf.txt"), "git stores the line endings of the path's filters")

	_, err = commands.SaveWorkingFileSide("crlf.txt", SideContent{Exists: true, Text: "a\r\nb\r\n"}, SideContent{}, "100644", false)
	assert.NoError(t, err)
	assert.Equal(t, "a\r\nb\r\n", readTestFile(t, root, "crlf.txt"), "the working file keeps its line endings")
}

func TestSaveKeepsTheExecutableMode(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "run.sh", "echo\n", 0o755)
	commands := saveTestCommands(t, root)
	loaded, err := commands.IndexEntry("run.sh")
	assert.NoError(t, err)

	_, err = commands.SaveIndexSide("run.sh", SideContent{Exists: true, Text: "echo two\n"}, loaded, "100644", false)
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(gitStageLine(t, root, "run.sh"), "100755 "), "the index keeps the mode of an existing entry")

	_, err = commands.SaveWorkingFileSide("run.sh", SideContent{Exists: true, Text: "echo two\n"}, SideContent{Exists: true, Text: "echo\n"}, "100644", false)
	assert.NoError(t, err)
	info, err := os.Stat(filepath.Join(root, "run.sh"))
	assert.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), info.Mode().Perm(), "the working file keeps its permissions")
}

func TestSaveSidesCreateNewFilesWithTheGivenMode(t *testing.T) {
	root := saveTestRepo(t)
	commands := saveTestCommands(t, root)

	_, err := commands.SaveIndexSide("new.sh", SideContent{Exists: true, Text: "x\n"}, TreeEntry{}, "100755", false)
	assert.NoError(t, err)
	assert.True(t, strings.HasPrefix(gitStageLine(t, root, "new.sh"), "100755 "))

	_, err = commands.SaveWorkingFileSide("new.sh", SideContent{Exists: true, Text: "x\n"}, SideContent{}, "100755", false)
	assert.NoError(t, err)
	info, err := os.Stat(filepath.Join(root, "new.sh"))
	assert.NoError(t, err)
	// The umask decides about the other bits.
	assert.NotZero(t, info.Mode().Perm()&0o100, "the new file is executable")
}

func TestSaveIndexSideAddsAndRemovesEntries(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "f.txt", "one\n", 0o644)
	commands := saveTestCommands(t, root)

	entry, err := commands.SaveIndexSide("added.txt", SideContent{Exists: true, Text: "hello\n"}, TreeEntry{}, "100644", false)
	assert.NoError(t, err)
	assert.Equal(t, "added.txt", entry.Path)
	assert.Equal(t, "hello\n", gitIndexBlob(t, root, "added.txt"))

	loaded, err := commands.IndexEntry("f.txt")
	assert.NoError(t, err)
	entry, err = commands.SaveIndexSide("f.txt", SideContent{}, loaded, "100644", false)
	assert.NoError(t, err)
	assert.Equal(t, TreeEntry{}, entry)
	assert.Empty(t, gitStageLine(t, root, "f.txt"), "the entry is removed")
	assert.Equal(t, "one\n", readTestFile(t, root, "f.txt"), "the working file is still there")
}

func TestSaveWorkingFileSideRemovesAndRecreatesInAMissingFolder(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "d/f.txt", "x\n", 0o644)
	commands := saveTestCommands(t, root)

	_, err := commands.SaveWorkingFileSide("d/f.txt", SideContent{}, SideContent{Exists: true, Text: "x\n"}, "100644", false)
	assert.NoError(t, err)
	_, err = os.Stat(filepath.Join(root, "d"))
	assert.NoError(t, err, "removing a file leaves its folder")

	// The folder is then removed with the file, as when a branch without it is checked out.
	assert.NoError(t, os.Remove(filepath.Join(root, "d")))
	state, err := commands.SaveWorkingFileSide("d/f.txt", SideContent{Exists: true, Text: "y\n"}, SideContent{}, "100644", false)
	assert.NoError(t, err)
	assert.Equal(t, SideContent{Exists: true, Text: "y\n"}, state)
	assert.Equal(t, "y\n", readTestFile(t, root, "d/f.txt"))
}

func TestSaveSidesOnlyChangeTheirOwnPath(t *testing.T) {
	root := saveTestRepo(t)
	// Glob characters, a leading dash and spaces: a path must match only itself.
	paths := []string{"a*.txt", "a2.txt", "a b.txt", "-dash.txt"}
	for _, path := range paths {
		commitTestFile(t, root, path, "orig\n", 0o644)
	}
	commands := saveTestCommands(t, root)

	for _, path := range paths {
		before := map[string]string{}
		for _, other := range paths {
			before[other] = gitIndexBlob(t, root, other)
		}
		loaded, err := commands.IndexEntry(path)
		assert.NoError(t, err)
		_, err = commands.SaveIndexSide(path, SideContent{Exists: true, Text: "index\n"}, loaded, "100644", false)
		assert.NoError(t, err)
		for _, other := range paths {
			if other == path {
				assert.Equal(t, "index\n", gitIndexBlob(t, root, other))
			} else {
				assert.Equal(t, before[other], gitIndexBlob(t, root, other), "saving %q changed %q in the index", path, other)
			}
		}
	}

	for _, path := range paths {
		before := map[string]string{}
		for _, other := range paths {
			before[other] = readTestFile(t, root, other)
		}
		_, err := commands.SaveWorkingFileSide(path, SideContent{Exists: true, Text: "working\n"}, SideContent{Exists: true, Text: "orig\n"}, "100644", false)
		assert.NoError(t, err)
		for _, other := range paths {
			if other == path {
				assert.Equal(t, "working\n", readTestFile(t, root, other))
			} else {
				assert.Equal(t, before[other], readTestFile(t, root, other), "saving %q changed %q on disk", path, other)
			}
		}
	}
}

func TestSaveSidesKeepAFileWithoutAFinalNewline(t *testing.T) {
	root := saveTestRepo(t)
	commands := saveTestCommands(t, root)
	content := SideContent{Exists: true, Text: "a\nb"}

	_, err := commands.SaveIndexSide("nonl.txt", content, TreeEntry{}, "100644", false)
	assert.NoError(t, err)
	assert.Equal(t, "a\nb", gitIndexBlob(t, root, "nonl.txt"))

	_, err = commands.SaveWorkingFileSide("nonl.txt", content, SideContent{}, "100644", false)
	assert.NoError(t, err)
	assert.Equal(t, "a\nb", readTestFile(t, root, "nonl.txt"))
}

func TestSaveIndexSideNeverResolvesAConflict(t *testing.T) {
	root := saveTestRepo(t)
	commitTestFile(t, root, "f.txt", "base\n", 0o644)
	gitTest(t, root, "checkout", "-q", "-b", "other")
	commitTestFile(t, root, "f.txt", "theirs\n", 0o644)
	gitTest(t, root, "checkout", "-q", "main")
	commitTestFile(t, root, "f.txt", "ours\n", 0o644)
	// The merge stops with a conflict, so git's exit code is not checked.
	_ = exec.Command("git", "-C", root, "merge", "-q", "other").Run()
	before := gitStageLine(t, root, "f.txt")
	assert.Equal(t, 3, len(strings.Split(before, "\n")), "the path is conflicted")

	_, err := saveTestCommands(t, root).
		SaveIndexSide("f.txt", SideContent{Exists: true, Text: "mine\n"}, TreeEntry{}, "100644", true)

	assert.ErrorContains(t, err, "f.txt has merge conflicts")
	assert.Equal(t, before, gitStageLine(t, root, "f.txt"))
}

package git_commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// ignoredDeleteRepo makes a repository with one commit, whose .gitignore ignores *.o, *.log and build/.
func ignoredDeleteRepo(t *testing.T) string {
	t.Helper()
	root := initHistoricalRepo(t)
	stopTrackingWrite(t, root, ".gitignore", "*.o\n*.log\nbuild/\n")
	stopTrackingWrite(t, root, "kept.txt", "kept\n")
	gitTest(t, root, "add", "-A")
	gitTest(t, root, "commit", "-qm", "base")
	return root
}

// listedFiles returns what IgnoredFilesUnder lists under the path, and fails the test when it can't.
func listedFiles(t *testing.T, root string, path string) IgnoredUnder {
	t.Helper()
	listed, err := stopTrackingTestCommands(t, root).IgnoredFilesUnder(path)
	noErrorOrFail(t, err)
	return listed
}

// deleteListed deletes what IgnoredFilesUnder lists under the selected path, and removes the empty folders.
func deleteListed(t *testing.T, root string, selected string, wholeFolder bool) DeleteResult {
	t.Helper()
	listed := listedFiles(t, root, selected)
	result := DeleteIgnoredFiles(root, selected, listed.Files, nil)
	noErrorOrFail(t, RemoveEmptyFolders(root, selected, wholeFolder, listed.Files))
	return result
}

// forceStage writes a file and adds it with git add -f, so that an ignored file is tracked.
func forceStage(t *testing.T, root, path, contents string) {
	t.Helper()
	stopTrackingWrite(t, root, path, contents)
	gitTest(t, root, "add", "-f", "--", path)
}

func assertExists(t *testing.T, path string) {
	t.Helper()
	_, err := os.Lstat(path)
	assert.NoError(t, err, path)
}

func assertGone(t *testing.T, path string) {
	t.Helper()
	_, err := os.Lstat(path)
	assert.True(t, os.IsNotExist(err), "%s should be gone", path)
}

func TestIgnoredFilesUnderListsFilesAndRepositoriesLiterally(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/a.o", "a")
	stopTrackingWrite(t, root, "build/sub/b.o", "b")
	stopTrackingWrite(t, root, "we*ird/x.o", "x")
	stopTrackingWrite(t, root, "weXird/y.o", "y")
	noErrorOrFail(t, os.MkdirAll(filepath.Join(root, "build", "nested"), 0o755))
	gitTest(t, root, "init", "-q", "build/nested")

	listed := listedFiles(t, root, "build")
	assert.Equal(t, []string{"build/a.o", "build/sub/b.o"}, listed.Files)
	assert.Equal(t, []string{"build/nested"}, listed.Repositories)

	// A literal name: the star is not a pattern that also matches weXird.
	assert.Equal(t, []string{"we*ird/x.o"}, listedFiles(t, root, "we*ird").Files)
	// A name that starts with a dash is still a path.
	stopTrackingWrite(t, root, "-dash.o", "d")
	assert.Equal(t, []string{"-dash.o"}, listedFiles(t, root, "-dash.o").Files)
}

func TestIgnoredFilesUnderLeavesOutTrackedFiles(t *testing.T) {
	root := ignoredDeleteRepo(t)
	forceStage(t, root, "build/tracked.o", "t")
	stopTrackingWrite(t, root, "build/x.o", "x")

	assert.Equal(t, []string{"build/x.o"}, listedFiles(t, root, "build").Files)
	tracked, err := stopTrackingTestCommands(t, root).TrackedFilesUnder("build")
	noErrorOrFail(t, err)
	assert.Equal(t, []string{"build/tracked.o"}, tracked)
}

func TestDeleteOneFileKeepsItsFolderAndSiblings(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/a.o", "a")
	stopTrackingWrite(t, root, "build/b.o", "b")

	listed := listedFiles(t, root, "build/a.o")
	assert.Equal(t, []string{"build/a.o"}, listed.Files)
	result := DeleteIgnoredFiles(root, "build/a.o", listed.Files, nil)
	noErrorOrFail(t, RemoveEmptyFolders(root, "build/a.o", false, listed.Files))

	assert.Equal(t, 1, result.Deleted)
	assert.Equal(t, 0, result.Left)
	assert.NoError(t, result.Err)
	assertGone(t, filepath.Join(root, "build", "a.o"))
	assertExists(t, filepath.Join(root, "build", "b.o"))
	assertExists(t, filepath.Join(root, "build"))
}

func TestDeleteFolderKeepsTrackedFileAndRepositoriesInIt(t *testing.T) {
	root := ignoredDeleteRepo(t)
	forceStage(t, root, "build/tracked.o", "t")
	stopTrackingWrite(t, root, "build/x.o", "x")
	stopTrackingWrite(t, root, "build/sub/y.o", "y")
	noErrorOrFail(t, os.MkdirAll(filepath.Join(root, "build", "nested"), 0o755))
	gitTest(t, root, "init", "-q", "build/nested")
	gitTest(t, root, "worktree", "add", "-q", "build/wt", "-b", "wt")

	listed := listedFiles(t, root, "build")
	assert.ElementsMatch(t, []string{"build/x.o", "build/sub/y.o"}, listed.Files)
	assert.ElementsMatch(t, []string{"build/nested", "build/wt"}, listed.Repositories)

	result := deleteListed(t, root, "build", true)
	assert.Equal(t, 2, result.Deleted)
	assertGone(t, filepath.Join(root, "build", "x.o"))
	assertGone(t, filepath.Join(root, "build", "sub"))
	assertExists(t, filepath.Join(root, "build", "tracked.o"))
	assertExists(t, filepath.Join(root, "build", "nested", ".git"))
	assertExists(t, filepath.Join(root, "build", "wt", ".git"))
	// The folder stays: it is not empty.
	assertExists(t, filepath.Join(root, "build"))
}

func TestDeleteRemovesEmptyFoldersDeepestFirst(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/a/b/c/deep.o", "d")
	stopTrackingWrite(t, root, "build/a/top.o", "t")

	deleteListed(t, root, "build", true)
	assertGone(t, filepath.Join(root, "build"))
	assertExists(t, filepath.Join(root, "kept.txt"))
}

func TestDeleteWithoutIncludingTheSelectedFolderKeepsIt(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/a/x.o", "x")
	noErrorOrFail(t, os.MkdirAll(filepath.Join(root, "build", "empty"), 0o755))

	// A folder that Git does not list as ignored: only the folders that the deletion left empty go.
	deleteListed(t, root, "build", false)
	assertExists(t, filepath.Join(root, "build"))
	assertGone(t, filepath.Join(root, "build", "a"))
	assertExists(t, filepath.Join(root, "build", "empty"))
}

func TestDeleteOnlyRemovesTheLinkWhenItPointsOutside(t *testing.T) {
	root := ignoredDeleteRepo(t)
	outside := t.TempDir()
	writeTestFile(t, filepath.Join(outside, "secret", "keep.txt"), []byte("keep\n"), 0o644)
	stopTrackingWrite(t, root, "build/x.o", "x")
	noErrorOrFail(t, os.Symlink(outside, filepath.Join(root, "build", "link")))

	listed := listedFiles(t, root, "build")
	assert.Contains(t, listed.Files, "build/link", "a link is listed as a file")
	deleteListed(t, root, "build", true)

	assertGone(t, filepath.Join(root, "build", "link"))
	assertExists(t, filepath.Join(outside, "secret", "keep.txt"))
	assertExists(t, outside)
}

func TestDeleteRefusesAFileWhoseParentWasReplacedByALink(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/sub/x.o", "x")
	listed := listedFiles(t, root, "build")
	assert.Equal(t, []string{"build/sub/x.o"}, listed.Files)

	// Between the listing and the deletion, sub is replaced by a link to a folder outside.
	outside := t.TempDir()
	writeTestFile(t, filepath.Join(outside, "x.o"), []byte("outside\n"), 0o644)
	noErrorOrFail(t, os.Rename(filepath.Join(root, "build", "sub"), filepath.Join(root, "build", "moved")))
	noErrorOrFail(t, os.Symlink(outside, filepath.Join(root, "build", "sub")))

	result := DeleteIgnoredFiles(root, "build", listed.Files, nil)
	assert.Equal(t, 0, result.Deleted)
	assert.Equal(t, 1, result.Left)
	assert.Error(t, result.Err)
	assertExists(t, filepath.Join(outside, "x.o"))
	assertExists(t, filepath.Join(root, "build", "moved", "x.o"))
}

func TestRemoveEmptyFoldersRefusesAFolderThatIsALink(t *testing.T) {
	root := ignoredDeleteRepo(t)
	outside := t.TempDir()
	noErrorOrFail(t, os.MkdirAll(filepath.Join(outside, "empty"), 0o755))
	noErrorOrFail(t, os.Symlink(outside, filepath.Join(root, "build")))

	// A link is not a folder to remove, so nothing below it is touched.
	noErrorOrFail(t, RemoveEmptyFolders(root, "build", true, []string{"build/empty/x.o"}))
	assertExists(t, filepath.Join(outside, "empty"))
}

func TestDeleteHandlesNamesWithSpacesStarsNonASCIIAndLeadingDash(t *testing.T) {
	root := ignoredDeleteRepo(t)
	names := []string{"sp ace.o", "ünï.o", "-dash.o", "st*ar.o"}
	for _, name := range names {
		stopTrackingWrite(t, root, name, "x")
	}

	listed := listedFiles(t, root, ".")
	assert.ElementsMatch(t, names, listed.Files)
	result := DeleteIgnoredFiles(root, ".", listed.Files, nil)
	assert.Equal(t, len(names), result.Deleted)
	assert.NoError(t, result.Err)
	for _, name := range names {
		assertGone(t, filepath.Join(root, name))
	}
	assertExists(t, filepath.Join(root, "kept.txt"))
}

func TestDeleteOnlyFilesThatAreStillIgnoredAfterTheQuestion(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/a.o", "a")
	stopTrackingWrite(t, root, "build/b.o", "b")
	first := listedFiles(t, root, "build").Files

	// a.o becomes tracked after the question was asked.
	gitTest(t, root, "add", "-f", "--", "build/a.o")

	second := listedFiles(t, root, "build").Files
	both := IntersectPaths(first, second)
	assert.Equal(t, []string{"build/b.o"}, both)

	result := DeleteIgnoredFiles(root, "build", both, nil)
	assert.Equal(t, 1, result.Deleted)
	assertExists(t, filepath.Join(root, "build", "a.o"))
	assertGone(t, filepath.Join(root, "build", "b.o"))
}

func TestDeleteRefusesPathsOutsideTheSelectedPath(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/a.o", "a")
	stopTrackingWrite(t, root, "other.o", "o")

	result := DeleteIgnoredFiles(root, "build", []string{"other.o", "../outside.o", "/etc/passwd", "build/../other.o"}, nil)
	assert.Equal(t, 0, result.Deleted)
	assert.Equal(t, 4, result.Left)
	assert.Error(t, result.Err)
	assertExists(t, filepath.Join(root, "other.o"))
	assertExists(t, filepath.Join(root, "build", "a.o"))
}

func TestDeleteUnremovableFileIsLeftAndTheOthersGo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root removes files whatever their folder's permissions")
	}
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/locked/stuck.o", "s")
	stopTrackingWrite(t, root, "build/free.o", "f")
	locked := filepath.Join(root, "build", "locked")
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	listed := listedFiles(t, root, "build")
	noErrorOrFail(t, os.Chmod(locked, 0o555))

	result := DeleteIgnoredFiles(root, "build", listed.Files, nil)
	assert.Equal(t, 1, result.Deleted)
	assert.Equal(t, 1, result.Left)
	assert.Error(t, result.Err)
	assertExists(t, filepath.Join(locked, "stuck.o"))
	assertGone(t, filepath.Join(root, "build", "free.o"))
}

func TestDeleteStopsBetweenFiles(t *testing.T) {
	root := ignoredDeleteRepo(t)
	for _, name := range []string{"build/1.o", "build/2.o", "build/3.o"} {
		stopTrackingWrite(t, root, name, "x")
	}
	listed := listedFiles(t, root, "build")

	asked := 0
	stop := func() bool {
		asked++
		return asked > 1
	}
	result := DeleteIgnoredFiles(root, "build", listed.Files, stop)
	assert.Equal(t, 1, result.Deleted)
	assert.Equal(t, 2, result.Left)
	assert.True(t, result.Stopped)
	assert.NoError(t, result.Err)
	assertExists(t, filepath.Join(root, "build", "2.o"))
	assertExists(t, filepath.Join(root, "build", "3.o"))
}

func TestIgnoredSizeCountsLinksAsLinks(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/a.o", "12345")
	noErrorOrFail(t, os.Symlink("/a/very/long/target/path/that/is/longer", filepath.Join(root, "build", "link.o")))

	size := IgnoredSize(root, []string{"build/a.o", "build/link.o", "build/missing.o"})
	info, err := os.Lstat(filepath.Join(root, "build", "link.o"))
	noErrorOrFail(t, err)
	assert.Equal(t, int64(5)+info.Size(), size)
}

func TestDeleteLeavesRepositoriesAsTheyWere(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "build/x.o", "x")
	noErrorOrFail(t, os.MkdirAll(filepath.Join(root, "build", "empty"), 0o755))
	// A repository without commits has empty folders in .git that Git needs.
	gitTest(t, root, "init", "-q", "build/sub/nested")
	noErrorOrFail(t, os.MkdirAll(filepath.Join(root, "build/sub/nested/empty"), 0o755))
	// Git lists the files of a linked worktree whose repository is gone as the folder's own.
	stopTrackingWrite(t, root, "build/lost/.git", "gitdir: /nonexistent/worktrees/lost\n")
	stopTrackingWrite(t, root, "build/lost/dir/work.txt", "only copy\n")

	listed := listedFiles(t, root, "build")
	assert.Equal(t, []string{"build/x.o"}, listed.Files)
	assert.ElementsMatch(t, []string{"build/sub/nested", "build/lost"}, listed.Repositories)

	deleteListed(t, root, "build", true)
	assertGone(t, filepath.Join(root, "build/x.o"))
	assertGone(t, filepath.Join(root, "build/empty"))
	assertExists(t, filepath.Join(root, "build/lost/dir/work.txt"))
	assertExists(t, filepath.Join(root, "build/sub/nested/empty"))
	assertExists(t, filepath.Join(root, "build/sub/nested/.git/refs/heads"))
	gitTest(t, filepath.Join(root, "build/sub/nested"), "status")
}

func TestDeleteFromTheRootLeavesTheRepositoryAsItWas(t *testing.T) {
	root := ignoredDeleteRepo(t)
	stopTrackingWrite(t, root, "src/gen/x.o", "x")
	noErrorOrFail(t, os.MkdirAll(filepath.Join(root, "empty"), 0o755))
	assertExists(t, filepath.Join(root, ".git/refs/tags"))

	deleteListed(t, root, ".", false)
	assertGone(t, filepath.Join(root, "src"))
	assertExists(t, filepath.Join(root, "empty"))
	assertExists(t, filepath.Join(root, ".git/refs/tags"))
	gitTest(t, root, "status")
}

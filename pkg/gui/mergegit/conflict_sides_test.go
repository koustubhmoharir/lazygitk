package mergegit

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// sideRepo is a repository in a temporary directory, changed by git commands.
type sideRepo struct {
	t    *testing.T
	root string
}

func newSideRepo(t *testing.T) *sideRepo {
	t.Helper()
	root := t.TempDir()
	t.Chdir(root)
	r := &sideRepo{t: t, root: root}
	r.git("init", "-q", "-b", "main")
	r.git("config", "user.name", "Test")
	r.git("config", "user.email", "test@example.com")
	r.git("config", "commit.gpgsign", "false")
	return r
}

func (r *sideRepo) git(args ...string) string {
	r.t.Helper()
	c := exec.Command("git", args...)
	c.Dir = r.root
	out, err := c.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// conflict runs a command that is expected to stop at conflicts.
func (r *sideRepo) conflict(args ...string) {
	r.t.Helper()
	c := exec.Command("git", args...)
	c.Dir = r.root
	if out, err := c.CombinedOutput(); err == nil {
		r.t.Fatalf("git %v: expected a conflict: %s", args, out)
	}
}

func (r *sideRepo) write(path, content string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.root, path), []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *sideRepo) commitFile(path, content, message string) {
	r.t.Helper()
	r.write(path, content)
	r.git("add", "--", path)
	r.git("commit", "-q", "-m", message)
}

// sides returns the sides of one conflicted path, as Files sees them.
func (r *sideRepo) sides(path string) FileSides {
	r.t.Helper()
	files, err := ConflictSides([]string{path})
	if err != nil || len(files) != 1 {
		r.t.Fatalf("ConflictSides: %v, %d files", err, len(files))
	}
	return files[0]
}

// baseRepo has a file on main, and branch topic with a change to it, made after main's.
func (r *sideRepo) baseRepo() {
	r.commitFile("file", "one\ntwo\nthree\n", "base")
}

func (r *sideRepo) mainAndTopic(mainChange, topicChange, topicMessage string) {
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("file", topicChange, topicMessage)
	r.git("checkout", "-q", "main")
	r.commitFile("file", mainChange, "main change")
}

func TestConflictSidesOfMergeNameBranches(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.mainAndTopic("main\ntwo\nthree\n", "topic\ntwo\nthree\n", "topic change")
	r.conflict("merge", "-q", "--no-edit", "topic")
	s := r.sides("file")
	assertNotNil(t, s.Current.Commit)
	assertNotNil(t, s.Incoming.Commit)
	assert.Equal(t, "main", SideName(*s.Current.Commit))
	assert.Equal(t, "topic", SideName(*s.Incoming.Commit))
	assert.True(t, s.HasAutoMerge)
}

func TestConflictSidesOfDetachedMergeNameCommits(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.mainAndTopic("main\ntwo\nthree\n", "topic\ntwo\nthree\n", "topic change")
	r.git("checkout", "-q", "--detach", "main")
	r.commitFile("file", "detached\ntwo\nthree\n", "detached change")
	detached := r.git("rev-parse", "HEAD")
	r.conflict("merge", "-q", "--no-edit", "topic")
	s := r.sides("file")
	assertNotNil(t, s.Current.Commit)
	assert.Equal(t, detached[:8]+` "detached change"`, SideName(*s.Current.Commit), "a detached HEAD is named by its commit")
	assert.Equal(t, "topic", SideName(*s.Incoming.Commit))
}

func assertNotNil(t *testing.T, v *Version, _ ...any) {
	t.Helper()
	if v == nil {
		t.Fatal("expected a commit to be identified")
	}
}

func TestSideNameOfCommitWithoutBranch(t *testing.T) {
	v := Version{Hash: "1a2b3c4d5e6f7a8b9c0d1a2b3c4d5e6f7a8b9c0d", Subject: "Fix the parser"}
	assert.Equal(t, `1a2b3c4d "Fix the parser"`, SideName(v))
	long := Version{Hash: "1a2b3c4d5e6f7a8b9c0d1a2b3c4d5e6f7a8b9c0d", Subject: strings.Repeat("x", 80)}
	assert.Equal(t, `1a2b3c4d "`+strings.Repeat("x", 49)+`…"`, SideName(long))
	assert.Equal(t, "topic", SideName(Version{Hash: "abc", Branch: "topic", Subject: "ignored"}))
}

func TestConflictSidesOfRebaseNameOntoAndCommit(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("file", "one\ntopic\nthree\n", "topic subject")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "one\nmain\nthree\n", "main subject")
	r.git("checkout", "-q", "topic")
	r.conflict("-c", "core.editor=true", "rebase", "main")
	s := r.sides("file")
	assertNotNil(t, s.Current.Commit)
	assertNotNil(t, s.Incoming.Commit)
	assert.Equal(t, "main", SideName(*s.Current.Commit), "the current side of a rebase is the commit it is rebased onto")
	assert.Equal(t, "topic", SideName(*s.Incoming.Commit), "the incoming side is the commit being applied")
}

func TestConflictSidesOfCherryPickNameCommit(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.git("checkout", "-q", "-b", "other")
	r.commitFile("file", "one\nother\nthree\n", "other subject")
	picked := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "one\nmain\nthree\n", "main change")
	r.git("branch", "-D", "other")
	r.conflict("cherry-pick", picked)
	s := r.sides("file")
	assertNotNil(t, s.Incoming.Commit)
	assert.Equal(t, picked, s.Incoming.Commit.Hash)
	assert.Equal(t, picked[:8]+` "other subject"`, SideName(*s.Incoming.Commit))
	assert.Equal(t, "main", SideName(*s.Current.Commit))
}

func TestConflictSidesOfRevertNameParentOfReverted(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.commitFile("file", "one\ntwo\nchanged\n", "change the third line")
	reverted := r.git("rev-parse", "HEAD")
	parent := r.git("rev-parse", "HEAD^")
	r.commitFile("file", "one\ntwo\nchanged again\n", "change it again")
	r.conflict("revert", "--no-edit", reverted)
	s := r.sides("file")
	assertNotNil(t, s.Incoming.Commit)
	assert.Equal(t, parent, s.Incoming.Commit.Hash)
}

func TestConflictSidesOfStashApplyNameStash(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.write("file", "one\nstashed\nthree\n")
	r.git("stash", "push", "-q", "-m", "work")
	stashed := r.git("rev-parse", "stash@{0}")
	r.commitFile("file", "one\nmain\nthree\n", "main change")
	c := exec.Command("git", "stash", "apply", "-q")
	c.Dir = r.root
	_, _ = c.CombinedOutput()
	s := r.sides("file")
	assertNotNil(t, s.Incoming.Commit)
	assert.Equal(t, stashed, s.Incoming.Commit.Hash)
}

func TestConflictSidesOfSquashMergeNameSquashedCommit(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("file", "one\ntopic\nthree\n", "topic subject")
	topic := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "one\nmain\nthree\n", "main change")
	c := exec.Command("git", "merge", "--squash", "topic")
	c.Dir = r.root
	_, _ = c.CombinedOutput()
	s := r.sides("file")
	assertNotNil(t, s.Incoming.Commit)
	assert.Equal(t, topic, s.Incoming.Commit.Hash)
}

func TestConflictSidesWithDeletedSideNameTheCommitWithoutTheFile(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.git("checkout", "-q", "-b", "topic")
	r.git("rm", "-q", "file")
	r.git("commit", "-q", "-m", "delete the file")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "one\nmain\nthree\n", "main change")
	c := exec.Command("git", "merge", "--no-edit", "topic")
	c.Dir = r.root
	_, _ = c.CombinedOutput()
	s := r.sides("file")
	assert.Empty(t, s.Incoming.Blob, "topic deleted the file")
	assertNotNil(t, s.Incoming.Commit, "a deleted side is named by the commit that lacks the file")
	assert.Equal(t, "topic", SideName(*s.Incoming.Commit))
	assert.NotEmpty(t, s.Current.Blob)
}

func TestWorkingBlobsMatchAutoMergeWhenUnedited(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.mainAndTopic("main\ntwo\nthree\n", "topic\ntwo\nthree\n", "topic change")
	c := exec.Command("git", "merge", "--no-edit", "topic")
	c.Dir = r.root
	_, _ = c.CombinedOutput()
	s := r.sides("file")
	working, err := WorkingBlobs([]string{"file", "missing"})
	assert.NoError(t, err)
	assert.Equal(t, s.AutoMerge, working[0], "the file Git's merge wrote is unedited")
	assert.Empty(t, working[1], "a missing file has no blob")

	r.write("file", "edited by hand\n")
	working, err = WorkingBlobs([]string{"file"})
	assert.NoError(t, err)
	assert.NotEqual(t, s.AutoMerge, working[0])
	assert.NotEqual(t, s.Current.Blob, working[0])
	assert.NotEqual(t, s.Incoming.Blob, working[0])
}

func TestConflictSidesIgnoresPathsThatAreNotConflicted(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	files, err := ConflictSides([]string{"file"})
	assert.NoError(t, err)
	assert.Empty(t, files)
}

// The files of one commit of a rebase may have changed at different points of the new branch. They still have one
// current side, which is where the rebase is now.
func TestConflictSidesOfSeveralFilesInARebaseAreOneCommit(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.commitFile("other", "base\n", "add other")
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("other", "topic first\n", "first")
	r.write("file", "topic\n")
	r.commitFile("other", "topic second\n", "second")
	r.git("commit", "-q", "--amend", "--no-edit", "file")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "main\n", "main file")
	r.commitFile("other", "main other\n", "main other")
	r.git("checkout", "-q", "topic")
	r.conflict("-c", "core.editor=true", "rebase", "main")
	r.commitFile("other", "resolved\n", "first, resolved")
	r.conflict("-c", "core.editor=true", "rebase", "--continue")

	files, err := ConflictSides([]string{"file", "other"})
	assert.NoError(t, err)
	assert.Len(t, files, 2)
	for _, f := range files {
		assertNotNil(t, f.Current.Commit)
		assertNotNil(t, f.Incoming.Commit)
		assert.Equal(t, r.git("rev-parse", "HEAD"), f.Current.Commit.Hash, f.Path)
		assert.Equal(t, "topic", SideName(*f.Incoming.Commit), f.Path)
	}
}

func TestWorkingBlobsOfSymlinksAreTheirTargets(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need a privilege on Windows")
	}
	r := newSideRepo(t)
	assert.NoError(t, os.Symlink("nowhere", filepath.Join(r.root, "link")))
	r.git("add", "link")
	working, err := WorkingBlobs([]string{"link"})
	assert.NoError(t, err)
	assert.Equal(t, r.git("rev-parse", ":link"), working[0])
}

func TestSubmoduleSidesAreCommits(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	sub := filepath.Join(r.root, "sub")
	r.git("init", "-q", "-b", "main", "sub")
	subGit := func(args ...string) string {
		return r.git(append([]string{"-C", sub, "-c", "user.name=T", "-c", "user.email=t@example.com"}, args...)...)
	}
	subGit("commit", "-q", "--allow-empty", "-m", "one")
	r.git("add", "sub")
	r.git("commit", "-q", "-m", "add sub")
	r.git("checkout", "-q", "-b", "topic")
	subGit("commit", "-q", "--allow-empty", "-m", "two")
	r.git("commit", "-q", "-am", "move sub")
	r.git("checkout", "-q", "main")
	r.git("rm", "-q", "--cached", "sub")
	r.git("commit", "-q", "-m", "remove sub")
	r.conflict("merge", "--no-edit", "topic")

	s := r.sides("sub")
	assert.Empty(t, s.Current.Blob)
	assert.True(t, s.Incoming.Submodule)
	assert.Equal(t, subGit("rev-parse", "HEAD"), s.Incoming.Blob)
	working, err := WorkingBlobs([]string{"sub"})
	assert.NoError(t, err)
	assert.Equal(t, s.Incoming.Blob, working[0])
}

func TestPatchConflictIsUneditedUntilTheFileChanges(t *testing.T) {
	r := newSideRepo(t)
	r.baseRepo()
	r.mainAndTopic("main\ntwo\nthree\n", "topic\ntwo\nthree\n", "topic change")
	patch := filepath.Join(t.TempDir(), "patch")
	assert.NoError(t, os.WriteFile(patch, []byte(r.git("diff", "--full-index", "main~1", "topic")+"\n"), 0o600))
	r.conflict("apply", "--3way", patch)

	s := r.sides("file")
	assert.False(t, s.HasAutoMerge)
	assert.True(t, IsUneditedMerge(s))
	content, err := os.ReadFile("file")
	assert.NoError(t, err)
	r.write("file", string(content)+"edited\n")
	assert.False(t, IsUneditedMerge(s))
}

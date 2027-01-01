package mergegit

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

func filediffDoc(content string) filediff.Document { return filediff.NewDocument(content) }

// wantRefusal checks that err is a refusal for reason.
func wantRefusal(t *testing.T, err error, reason Reason) {
	t.Helper()
	var r Refusal
	if !errors.As(err, &r) || r.Reason != reason {
		t.Fatalf("got %v, want a refusal for reason %d", err, reason)
	}
}

// wantBug checks that err is a bug of lazygitk, which is not a refusal.
func wantBug(t *testing.T, err error) {
	t.Helper()
	var r Refusal
	if err == nil || errors.As(err, &r) || !strings.Contains(err.Error(), "Bug in lazygitk") {
		t.Fatalf("got %v, want a bug of lazygitk", err)
	}
}

// conflictedRepo has file conflicted, with main's and topic's versions of it.
func conflictedRepo(t *testing.T) *sideRepo {
	r := newSideRepo(t)
	r.commitFile("file", "base\n", "base")
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("file", "topic\n", "topic")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "main\n", "main")
	r.conflict("merge", "topic")
	return r
}

func TestLiveRefusesFilesThatAreNotConflicted(t *testing.T) {
	r := newSideRepo(t)
	r.commitFile("plain", "text\n", "plain")
	_, err := Live("plain")
	wantRefusal(t, err, NoConflicts)
	assert.Contains(t, err.Error(), "plain")
}

func TestLiveRefusesBinaryStages(t *testing.T) {
	r := newSideRepo(t)
	r.commitFile("bin", "base\x00\n", "base")
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("bin", "topic\x00\n", "topic")
	r.git("checkout", "-q", "main")
	r.commitFile("bin", "main\x00\n", "main")
	r.conflict("merge", "topic")
	_, err := Live("bin")
	wantRefusal(t, err, Binary)
}

func TestLiveRefusesBinaryWorkingFile(t *testing.T) {
	r := conflictedRepo(t)
	r.write("file", "main\x00\n")
	_, err := Live("file")
	wantRefusal(t, err, Binary)
}

func TestLiveRefusesSymlinkInConflict(t *testing.T) {
	r := newSideRepo(t)
	r.commitFile("file", "base\n", "base")
	r.git("checkout", "-q", "-b", "topic")
	if err := os.Remove(filepath.Join(r.root, "file")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere", filepath.Join(r.root, "file")); err != nil {
		t.Fatal(err)
	}
	r.git("add", "file")
	r.git("commit", "-q", "-m", "link")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "main\n", "main")
	r.conflict("merge", "topic")
	_, err := Live("file")
	wantRefusal(t, err, SymlinkInConflict)
}

func TestLiveRefusesSubmoduleInConflict(t *testing.T) {
	r := newSideRepo(t)
	r.commitFile("file", "base\n", "base")
	head := r.git("rev-parse", "HEAD")
	r.git("checkout", "-q", "-b", "topic")
	r.git("rm", "-q", "file")
	r.git("update-index", "--add", "--cacheinfo", "160000,"+head+",file")
	r.git("commit", "-q", "-m", "submodule")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "main\n", "main")
	r.conflict("merge", "topic")
	_, err := Live("file")
	wantRefusal(t, err, SubmoduleInConflict)
}

func TestLiveRefusesWorkingFileThatIsNotRegular(t *testing.T) {
	r := conflictedRepo(t)
	if err := os.Remove(filepath.Join(r.root, "file")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(r.root, "file"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Live("file")
	wantRefusal(t, err, NotRegular)
}

func TestLiveRefusesWorkingSymlinkInConflict(t *testing.T) {
	r := conflictedRepo(t)
	if err := os.Remove(filepath.Join(r.root, "file")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("elsewhere", filepath.Join(r.root, "file")); err != nil {
		t.Fatal(err)
	}
	_, err := Live("file")
	wantRefusal(t, err, SymlinkInConflict)
}

func TestLiveRefusesFolderAboveFileThatIsNotInTheRepository(t *testing.T) {
	r := newSideRepo(t)
	outside := t.TempDir()
	if err := os.Mkdir(filepath.Join(r.root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	r.commitFile("dir/file", "base\n", "base")
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("dir/file", "topic\n", "topic")
	r.git("checkout", "-q", "main")
	r.commitFile("dir/file", "main\n", "main")
	r.conflict("merge", "topic")
	if err := os.RemoveAll(filepath.Join(r.root, "dir")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(r.root, "dir")); err != nil {
		t.Fatal(err)
	}
	_, err := Live("dir/file")
	wantRefusal(t, err, FolderNotInRepo)
	var got Refusal
	errors.As(err, &got)
	assert.Equal(t, "dir", got.Folder)
	assert.Equal(t, "dir/file", got.Path)
}

func TestLoadRefusesHistoricalVersionsThatAreSymlinksSubmodulesAndBinary(t *testing.T) {
	r := newSideRepo(t)
	r.commitFile("binary", "base\n", "base")
	head := r.git("rev-parse", "HEAD")
	if err := os.Symlink("elsewhere", filepath.Join(r.root, "link")); err != nil {
		t.Fatal(err)
	}
	r.git("add", "link")
	r.git("update-index", "--add", "--cacheinfo", "160000,"+head+",sub")
	r.git("commit", "-q", "-m", "links")
	// commit -a would drop the submodule, which has no folder in the working tree.
	r.write("binary", "topic\x00\n")
	r.git("add", "binary")
	r.git("commit", "-q", "-m", "binary")
	commit := r.git("rev-parse", "HEAD")
	for path, reason := range map[string]Reason{"link": Symlink, "sub": Submodule, "binary": Binary} {
		review := &ReviewSet{root: r.root, Versions: [4]Version{{Hash: commit}, {Hash: commit}, {Hash: commit}}, Merge: Version{Hash: commit}, merge: commit, final: commit}
		_, err := review.Load(path)
		wantRefusal(t, err, reason)
	}
}

func TestPrepareReviewRefusesWhatCannotBeReviewed(t *testing.T) {
	t.Run("not a merge", func(t *testing.T) {
		r := newSideRepo(t)
		r.commitFile("file", "one\n", "one")
		_, err := PrepareReview("HEAD", "")
		wantRefusal(t, err, NotMerge)
	})

	t.Run("more than two parents", func(t *testing.T) {
		r := newSideRepo(t)
		r.commitFile("file", "one\n", "one")
		for _, name := range []string{"a", "b", "c"} {
			r.git("checkout", "-q", "-b", name, "main")
			r.commitFile(name, name+"\n", name)
		}
		r.git("checkout", "-q", "main")
		r.git("merge", "-q", "--no-edit", "a", "b", "c")
		parents := len(strings.Fields(r.git("rev-list", "--parents", "-n", "1", "HEAD"))) - 1
		_, err := PrepareReview("HEAD", "")
		wantRefusal(t, err, TooManyParents)
		var got Refusal
		errors.As(err, &got)
		assert.Equal(t, parents, got.Count)
	})

	t.Run("no common history", func(t *testing.T) {
		r := newSideRepo(t)
		r.commitFile("file", "one\n", "one")
		r.git("checkout", "-q", "--orphan", "other")
		r.git("rm", "-q", "-rf", ".")
		r.commitFile("other", "other\n", "other")
		r.git("checkout", "-q", "main")
		r.git("merge", "-q", "--no-edit", "--allow-unrelated-histories", "other")
		_, err := PrepareReview("HEAD", "")
		wantRefusal(t, err, NoCommonHistory)
	})

	t.Run("several merge bases", func(t *testing.T) {
		r := newSideRepo(t)
		r.commitFile("base", "base\n", "base")
		r.git("checkout", "-q", "-b", "x")
		r.commitFile("x1", "x1\n", "x1")
		x1 := r.git("rev-parse", "HEAD")
		r.git("checkout", "-q", "-b", "y", "main")
		r.commitFile("y1", "y1\n", "y1")
		y1 := r.git("rev-parse", "HEAD")
		// Criss-cross: each branch merges the other's first commit, so two commits are merge bases.
		r.git("merge", "-q", "--no-edit", x1)
		r.git("checkout", "-q", "x")
		r.git("merge", "-q", "--no-edit", y1)
		x2 := r.git("rev-parse", "HEAD")
		y2 := r.git("rev-parse", "y")
		r.git("checkout", "-q", "-b", "merged", x2)
		r.git("merge", "-q", "--no-edit", y2)
		_, err := PrepareReview("HEAD", "")
		wantRefusal(t, err, MergeBases)
		var got Refusal
		errors.As(err, &got)
		assert.Equal(t, 2, got.Count)
	})

	t.Run("final is not a hash", func(t *testing.T) {
		r := newSideRepo(t)
		r.commitFile("file", "base\n", "base")
		r.git("checkout", "-q", "-b", "topic")
		r.commitFile("other", "topic\n", "topic")
		r.git("checkout", "-q", "main")
		r.commitFile("file", "main\n", "main")
		r.git("merge", "-q", "--no-edit", "topic")
		for _, final := range []string{"HEAD", "main", "abc", "zzzz"} {
			_, err := PrepareReview("HEAD", final)
			wantRefusal(t, err, NotHash)
		}
	})

	t.Run("option as revision is a bug", func(t *testing.T) {
		r := newSideRepo(t)
		r.commitFile("file", "base\n", "base")
		r.git("checkout", "-q", "-b", "topic")
		r.commitFile("other", "topic\n", "topic")
		r.git("checkout", "-q", "main")
		r.commitFile("file", "main\n", "main")
		r.git("merge", "-q", "--no-edit", "topic")
		_, err := PrepareReview("-x", "")
		wantBug(t, err)
	})
}

func TestLiveBugForAPathOutsideTheRepository(t *testing.T) {
	newSideRepo(t)
	_, err := Live("../outside")
	wantBug(t, err)
}

func TestReadOnlyFinalCannotBeSaved(t *testing.T) {
	r := newSideRepo(t)
	r.commitFile("file", "base\n", "base")
	r.git("checkout", "-q", "-b", "topic")
	r.commitFile("other", "topic\n", "topic")
	r.git("checkout", "-q", "main")
	r.commitFile("file", "main\n", "main")
	r.git("merge", "-q", "--no-edit", "topic")
	review, err := PrepareReview("HEAD", "")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := review.Load("file")
	if err != nil {
		t.Fatal(err)
	}
	wantRefusal(t, loaded.Save(loaded.Docs[3]), ReadOnly)
}

// saveTarget is a live conflict that has been opened, and Save is tried on it.
func saveTarget(t *testing.T) (*sideRepo, *File) {
	t.Helper()
	r := conflictedRepo(t)
	f, err := Live("file")
	if err != nil {
		t.Fatal(err)
	}
	return r, f
}

func TestSaveRefusesAChangeOnDiskUnlessOverwritten(t *testing.T) {
	r, f := saveTarget(t)
	r.write("file", "external\n")
	wantRefusal(t, f.Save(f.Docs[3]), WorkingChanged)

	// Overwriting replaces the file without comparing it, and the index is still compared.
	if err := f.SaveOverwriting(filediffDoc("manual\n")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(r.root, "file"))
	if err != nil || string(b) != "manual\n" {
		t.Fatalf("overwrite left %q: %v", b, err)
	}
	reopened, err := Live("file")
	if err != nil || reopened.Docs[3].Content() != "manual\n" {
		t.Fatalf("overwritten file not read back: %v", err)
	}
}

func TestSaveRefusesAnIndexChangedSinceOpening(t *testing.T) {
	t.Run("staged outside the editor", func(t *testing.T) {
		r, f := saveTarget(t)
		r.git("add", "file")
		wantRefusal(t, f.Save(f.Docs[3]), IndexStaged)
		wantRefusal(t, f.SaveOverwriting(f.Docs[3]), IndexStaged)
	})

	t.Run("removed from the index", func(t *testing.T) {
		r, f := saveTarget(t)
		r.git("rm", "--cached", "-q", "-f", "file")
		wantRefusal(t, f.Save(f.Docs[3]), IndexRemoved)
		wantRefusal(t, f.SaveOverwriting(f.Docs[3]), IndexRemoved)
	})

	t.Run("another version in the index", func(t *testing.T) {
		r, f := saveTarget(t)
		// Replace the stage 2 blob with another one, as a tool would.
		entries := strings.Split(r.git("ls-files", "-s", "--", "file"), "\n")
		var stage2 string
		for _, e := range entries {
			if strings.HasSuffix(e, " 2\tfile") {
				stage2 = e
			}
		}
		if stage2 == "" {
			t.Fatalf("no stage 2 in %v", entries)
		}
		fields := strings.Fields(stage2)
		replaced := fields[0] + " " + hashOf(t, r, "replacement\n") + " 2\tfile\n"
		c := exec.Command("git", "update-index", "--index-info")
		c.Dir = r.root
		c.Stdin = strings.NewReader(replaced)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("update-index: %v: %s", err, out)
		}
		wantRefusal(t, f.Save(f.Docs[3]), IndexChanged)
		wantRefusal(t, f.SaveOverwriting(f.Docs[3]), IndexChanged)
	})
}

// hashOf stores content in the object database and returns its blob.
func hashOf(t *testing.T, r *sideRepo, content string) string {
	t.Helper()
	c := exec.Command("git", "hash-object", "-w", "--stdin")
	c.Dir = r.root
	c.Stdin = strings.NewReader(content)
	out, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func TestSaveRefusesAFileThatBecameAnotherKind(t *testing.T) {
	t.Run("symbolic link", func(t *testing.T) {
		r, f := saveTarget(t)
		if err := os.Remove(filepath.Join(r.root, "file")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("elsewhere", filepath.Join(r.root, "file")); err != nil {
			t.Fatal(err)
		}
		wantRefusal(t, f.Save(f.Docs[3]), SymlinkInConflict)
	})

	t.Run("folder", func(t *testing.T) {
		r, f := saveTarget(t)
		if err := os.Remove(filepath.Join(r.root, "file")); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(filepath.Join(r.root, "file"), 0o755); err != nil {
			t.Fatal(err)
		}
		wantRefusal(t, f.Save(f.Docs[3]), NotRegular)
	})

	t.Run("binary", func(t *testing.T) {
		r, f := saveTarget(t)
		r.write("file", "binary\x00\n")
		wantRefusal(t, f.Save(f.Docs[3]), Binary)
	})
}

func TestSaveWritesAResolvedFileAndStagesNothing(t *testing.T) {
	r, f := saveTarget(t)
	if err := f.Save(filediffDoc("resolved\n")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(r.root, "file"))
	if err != nil || string(b) != "resolved\n" {
		t.Fatalf("saved %q: %v", b, err)
	}
	if out, err := index(r.root, "file"); err != nil || !strings.Contains(string(out), " 3\tfile") {
		t.Fatal("save staged the conflict")
	}
}

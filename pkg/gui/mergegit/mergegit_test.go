package mergegit

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
)

func TestLiveConflictAndStaleSave(t *testing.T) {
	root := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = root
		if b, e := c.CombinedOutput(); e != nil {
			t.Fatalf("git %v: %v: %s", args, e, b)
		}
	}
	run("init", "-q")
	run("config", "user.name", "Test")
	run("config", "user.email", "test@example.com")
	path := filepath.Join(root, "file")
	write := func(s string) {
		t.Helper()
		if e := os.WriteFile(path, []byte(s), 0o644); e != nil {
			t.Fatal(e)
		}
	}
	write("base\n")
	run("add", "file")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "side")
	write("side\n")
	run("commit", "-qam", "side")
	run("checkout", "-q", "-")
	write("main\n")
	run("commit", "-qam", "main")
	c := exec.Command("git", "merge", "side")
	c.Dir = root
	if e := c.Run(); e == nil {
		t.Fatal("expected conflict")
	}
	t.Chdir(root)
	f, e := Live("file")
	if e != nil {
		t.Fatal(e)
	}
	if f.Docs[0].Content() != "base\n" || f.Docs[1].Content() != "main\n" || f.Docs[2].Content() != "side\n" {
		t.Fatal("incorrect stages")
	}
	if f.Versions[3].Hash != "Work" || len(f.Versions[0].Hash) < 40 || len(f.Versions[1].Hash) < 40 || len(f.Versions[2].Hash) < 40 {
		t.Fatalf("missing live versions: %+v", f.Versions)
	}
	if !strings.Contains(f.Versions[1].Details, "Author: Test") || !strings.Contains(f.Versions[1].Details, "Parents:") || !strings.Contains(f.Versions[1].Details, "main") {
		t.Fatalf("incomplete details: %s", f.Versions[1].Details)
	}
	if f.Versions[2].Branch != "side" {
		t.Fatalf("missing branch: %+v", f.Versions[2])
	}
	if err := f.Save(filediff.NewDocument("manual\n")); err != nil {
		t.Fatal(err)
	}
	if out, err := index(root, "file"); err != nil || !strings.Contains(string(out), " 3\tfile") {
		t.Fatal("save staged the conflict")
	}
	reopened, err := Live("file")
	if err != nil || reopened.Docs[3].Content() != "manual\n" {
		t.Fatal("marker-free resolution lost")
	}
	write("external\n")
	if e = f.Save(filediff.NewDocument("result\n")); e == nil {
		t.Fatal("accepted stale worktree")
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != "external\n" {
		t.Fatalf("overwrote external edit: %q %v", b, e)
	}
	// Finish a real merge and inspect both the original result and later work.
	write("resolved\n")
	run("add", "file")
	run("commit", "-qm", "merge")
	loadReview := func(merge, final string) (*ReviewSet, error) {
		r, err := PrepareReview(merge, final)
		if err != nil {
			return nil, err
		}
		return r, r.ListFiles()
	}
	review, err := loadReview("HEAD", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(review.Files) != 1 || review.Files[0].Path != "file" || !review.Files[0].Both || !review.Files[0].Novel || !review.Files[0].Remerge {
		t.Fatalf("unexpected review: %+v", review.Files)
	}
	loaded, err := review.Load("file")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Docs[3].Content() != "resolved\n" {
		t.Fatal("incorrect merge result")
	}
	write("later\n")
	review, err = loadReview("HEAD", "Work")
	if err != nil {
		t.Fatal(err)
	}
	if len(review.Files) != 1 || !review.Files[0].Since {
		t.Fatalf("unexpected work review: %+v", review.Files)
	}
	loaded, err = review.Load("file")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Merge == nil || loaded.Merge.Content() != "resolved\n" {
		t.Fatal("merge result not retained")
	}
	run("add", "file")
	if err := loaded.Save(filediff.NewDocument("oops\n")); err == nil {
		t.Fatal("accepted changed index")
	}
	run("commit", "-qm", "after")
	v, err := version(root, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	review, err = loadReview("HEAD^", v.Hash)
	if err != nil || len(review.Files) != 1 || !review.Files[0].Since {
		t.Fatalf("later commit: %v %+v", err, review)
	}
	if _, err = loadReview("HEAD^", "--help"); err == nil {
		t.Fatal("accepted option as final revision")
	}
}

func TestValidTakesGitPathsInFolders(t *testing.T) {
	for path, want := range map[string]bool{
		"file": true, "dir/file": true, "a/b c/d.txt": true,
		"": false, ".": false, "../file": false, "dir/../file": false, "dir//file": false, "/file": false,
	} {
		if got := valid(path); got != want {
			t.Errorf("valid(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestCommitsAfter(t *testing.T) {
	// newRepo makes a repository on master with a base commit, and returns its commit helpers.
	newRepo := func(t *testing.T) (run func(args ...string) string, commit func(name string) string) {
		root := t.TempDir()
		t.Chdir(root)
		run = func(args ...string) string {
			t.Helper()
			c := exec.Command("git", args...)
			c.Dir = root
			b, e := c.CombinedOutput()
			if e != nil {
				t.Fatalf("git %v: %v: %s", args, e, b)
			}
			return strings.TrimSpace(string(b))
		}
		commit = func(name string) string {
			t.Helper()
			if e := os.WriteFile(filepath.Join(root, name), []byte(name+"\n"), 0o644); e != nil {
				t.Fatal(e)
			}
			run("add", name)
			run("commit", "-qm", "commit "+name)
			return run("rev-parse", "HEAD")
		}
		run("init", "-q", "-b", "master")
		run("config", "user.name", "Test")
		run("config", "user.email", "test@example.com")
		commit("base")
		return run, commit
	}
	// subjects returns the subjects of the commits listed after merge.
	subjects := func(t *testing.T, merge string) []string {
		t.Helper()
		commits, err := CommitsAfter(merge)
		if err != nil {
			t.Fatal(err)
		}
		var s []string
		for _, c := range commits {
			s = append(s, c.Subject)
		}
		return s
	}

	t.Run("linear history", func(t *testing.T) {
		run, commit := newRepo(t)
		run("checkout", "-qb", "side")
		commit("side")
		run("checkout", "-q", "master")
		commit("main")
		run("merge", "-q", "--no-edit", "side")
		m := run("rev-parse", "HEAD")
		commit("after1")
		commit("after2")
		if got, want := subjects(t, m), []string{"commit after1", "commit after2"}; !slices.Equal(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("nothing after the merge", func(t *testing.T) {
		run, commit := newRepo(t)
		run("checkout", "-qb", "side")
		commit("side")
		run("checkout", "-q", "master")
		commit("main")
		run("merge", "-q", "--no-edit", "side")
		if got := subjects(t, run("rev-parse", "HEAD")); len(got) != 0 {
			t.Fatalf("got %q, want none", got)
		}
	})

	t.Run("side branch merged later", func(t *testing.T) {
		run, commit := newRepo(t)
		run("checkout", "-qb", "side")
		commit("side")
		run("checkout", "-q", "master")
		commit("main")
		run("merge", "-q", "--no-edit", "side")
		m := run("rev-parse", "HEAD")
		commit("after1")
		run("checkout", "-qb", "later", "HEAD~1")
		commit("later")
		run("checkout", "-q", "master")
		run("merge", "-q", "--no-edit", "later")
		// The merge made later still comes last: it is made after both commits.
		got := subjects(t, m)
		if len(got) != 3 || got[2] != "Merge branch 'later'" || !slices.Equal(sorted(got[:2]), []string{"commit after1", "commit later"}) {
			t.Fatalf("got %q, want the two commits and then the merge", got)
		}
	})

	t.Run("HEAD without the merge", func(t *testing.T) {
		run, commit := newRepo(t)
		run("checkout", "-qb", "feature")
		commit("feature")
		run("checkout", "-qb", "other", "master")
		commit("other")
		run("checkout", "-q", "feature")
		run("merge", "-q", "--no-edit", "other")
		m := run("rev-parse", "HEAD")
		commit("feature2")
		run("checkout", "-q", "master")
		commit("masteronly")
		// master does not contain the merge, so commits on other branches are listed
		// when they are made after it, and master's own commit is not.
		if got, want := subjects(t, m), []string{"commit feature2"}; !slices.Equal(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}

func TestResolveCommit(t *testing.T) {
	r := newSideRepo(t)
	r.commitFile("file", "base\n", "base")
	r.git("tag", "-a", "-m", "tag", "v1")
	head, err := ResolveCommit("HEAD")
	if err != nil || len(head) < 40 {
		t.Fatalf("HEAD is %q, %v", head, err)
	}
	for _, name := range []string{"main", "v1", head, head[:8]} {
		if got, err := ResolveCommit(name); err != nil || got != head {
			t.Errorf("%s is %q, %v; want %s", name, got, err, head)
		}
	}
	for _, name := range []string{"nothing", "Work", "--all", "HEAD:file"} {
		_, err := ResolveCommit(name)
		wantRefusal(t, err, NoSuchCommit)
	}
	_, err = ResolveCommit("")
	wantRefusal(t, err, NotHash)
}

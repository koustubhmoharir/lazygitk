package mergegit

import (
	"os"
	"os/exec"
	"path/filepath"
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

package oscommands

import (
	"testing"
)

func TestReadsOnly(t *testing.T) {
	scenarios := []struct {
		args []string
		want bool
	}{
		{[]string{"git", "log", "--oneline"}, true},
		{[]string{"git", "status", "--porcelain"}, true},
		{[]string{"git", "diff", "--stat"}, true},
		{[]string{"git", "diff-tree", "HEAD"}, true},
		{[]string{"git", "difftool"}, false},
		{[]string{"git", "show", "HEAD"}, true},
		{[]string{"git", "rev-parse", "HEAD"}, true},
		{[]string{"git", "version"}, true},
		{[]string{"git", "ls-remote", "origin"}, true},
		{[]string{"git", "grep", "needle"}, true},
		{[]string{"git", "cat-file", "-p", "HEAD"}, true},
		{[]string{"git", "var", "GIT_EDITOR"}, true},
		{[]string{"git", "-c", "core.quotePath=false", "log"}, true},
		{[]string{"git", "-C", "/some/dir", "status"}, true},
		{[]string{"git", "--git-dir=/x/.git", "diff"}, true},
		{[]string{"git", "--git-dir", "/x/.git", "diff"}, true},
		{[]string{"git", "--no-pager", "--literal-pathspecs", "show"}, true},
		{[]string{"git", "config", "--get", "user.name"}, true},
		{[]string{"git", "config", "--global", "--get-all", "user.email"}, true},
		{[]string{"git", "config", "--list"}, true},
		{[]string{"git", "config", "-l"}, true},
		{[]string{"git", "config", "user.name", "x"}, false},
		{[]string{"git", "config", "--unset", "user.name"}, false},
		{[]string{"git", "config", "--add", "a.b", "c"}, false},
		{[]string{"git", "config", "--get", "a.b", "c"}, false},
		{[]string{"git", "config", "alias.x", "-l"}, false},
		{[]string{"git", "symbolic-ref", "HEAD"}, true},
		{[]string{"git", "symbolic-ref", "--short", "HEAD"}, true},
		{[]string{"git", "symbolic-ref", "HEAD", "refs/heads/main"}, false},
		{[]string{"git", "symbolic-ref", "-d", "refs/x"}, false},
		{[]string{"git", "stash", "list"}, true},
		{[]string{"git", "stash", "show", "-p"}, true},
		{[]string{"git", "stash", "push"}, false},
		{[]string{"git", "stash"}, false},
		{[]string{"git", "worktree", "list"}, true},
		{[]string{"git", "worktree", "add", "../x"}, false},
		{[]string{"git", "reflog", "show"}, true},
		{[]string{"git", "reflog", "expire"}, false},
		{[]string{"git", "fetch", "origin"}, false},
		{[]string{"git", "push"}, false},
		{[]string{"git", "commit", "-m", "x"}, false},
		{[]string{"git", "rebase", "main"}, false},
		{[]string{"git", "checkout", "main"}, false},
		{[]string{"git", "unknown-command"}, false},
		{[]string{"git", "-x", "log"}, false},
		{[]string{"git", "-c"}, false},
		{[]string{"git"}, false},
		{[]string{"sh", "-c", "git log"}, false},
		{[]string{"ls", "-l"}, false},
		{[]string{}, false},
	}
	for _, scenario := range scenarios {
		if got := ReadsOnly(scenario.args); got != scenario.want {
			t.Errorf("ReadsOnly(%q) = %t, want %t", scenario.args, got, scenario.want)
		}
	}
}

func TestStopsWithoutAsking(t *testing.T) {
	scenarios := []struct {
		args []string
		want bool
	}{
		{[]string{"git", "status"}, true},
		{[]string{"git", "fetch", "origin"}, true},
		{[]string{"git", "-C", "/x", "push", "origin", "main"}, true},
		{[]string{"git", "clone", "--progress", "--", "url", "dir"}, true},
		{[]string{"git", "rebase", "main"}, false},
		{[]string{"git", "merge", "main"}, false},
		{[]string{"git", "commit"}, false},
		{[]string{"git", "pull"}, false},
		{[]string{"ls", "fetch"}, false},
		{[]string{"sh", "-c", "git fetch"}, false},
	}
	for _, scenario := range scenarios {
		if got := StopsWithoutAsking(scenario.args); got != scenario.want {
			t.Errorf("StopsWithoutAsking(%q) = %t, want %t", scenario.args, got, scenario.want)
		}
	}
}

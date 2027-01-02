package git_commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

// submoduleSyncRepos is a parent with the submodule "sub", cloned from a bare
// remote that "lib" publishes to. Parent and submodule are on main, and base is
// the recorded commit.
type submoduleSyncRepos struct {
	t                               *testing.T
	dir, root, sub, lib, bare, base string
}

func submoduleSyncEnvironment(t *testing.T) {
	t.Helper()
	for name, value := range map[string]string{
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_NOSYSTEM": "1",
		"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "protocol.file.allow", "GIT_CONFIG_VALUE_0": "always",
		"GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.invalid",
		"GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.invalid",
	} {
		t.Setenv(name, value)
	}
}

func newSubmoduleSyncRepos(t *testing.T) submoduleSyncRepos {
	t.Helper()
	submoduleSyncEnvironment(t)
	dir := t.TempDir()
	r := submoduleSyncRepos{t: t, dir: dir, root: filepath.Join(dir, "parent")}
	r.sub = filepath.Join(r.root, "sub")
	r.lib, r.bare = r.newLibrary("lib")
	r.base = gitTest(t, r.lib, "rev-parse", "HEAD")
	gitTest(t, dir, "init", "-q", "-b", "main", r.root)
	gitTest(t, r.root, "submodule", "add", "-q", r.bare, "sub")
	gitTest(t, r.root, "commit", "-qm", "add submodule")
	return r
}

func (r submoduleSyncRepos) newLibrary(name string) (string, string) {
	r.t.Helper()
	work, bare := filepath.Join(r.dir, name), filepath.Join(r.dir, name+".git")
	gitTest(r.t, r.dir, "init", "--bare", "-q", "-b", "main", bare)
	gitTest(r.t, r.dir, "init", "-q", "-b", "main", work)
	branchPlacementTestCommit(r.t, work, "file", "base\n", name+" base")
	gitTest(r.t, work, "remote", "add", "origin", bare)
	gitTest(r.t, work, "push", "-q", "origin", "main")
	return work, bare
}

// publish adds a commit changing file to a branch of the submodule's remote,
// which the submodule does not learn of until it fetches.
func (r submoduleSyncRepos) publish(branch, file string) string {
	r.t.Helper()
	gitTest(r.t, r.lib, "checkout", "-q", "-B", branch)
	oid := branchPlacementTestCommit(r.t, r.lib, file, branch+" "+file+"\n", branch+" "+file)
	gitTest(r.t, r.lib, "push", "-q", "origin", branch)
	gitTest(r.t, r.lib, "checkout", "-q", "main")
	return oid
}

func (r submoduleSyncRepos) fetch() {
	r.t.Helper()
	gitTest(r.t, r.sub, "fetch", "-q")
}

// parentBranch creates a parent branch recording oid for "sub",
// and leaves the parent on main.
func (r submoduleSyncRepos) parentBranch(branch, oid string) {
	r.t.Helper()
	gitTest(r.t, r.root, "checkout", "-q", "-b", branch)
	gitTest(r.t, r.root, "update-index", "--cacheinfo", "160000,"+oid+",sub")
	gitTest(r.t, r.root, "commit", "-qm", branch)
	gitTest(r.t, r.root, "checkout", "-q", "main")
}

func (r submoduleSyncRepos) commands() *SubmoduleCommands {
	r.t.Helper()
	return NewSubmoduleCommands(branchSyncTestCommands(r.t, r.root).GitCommon)
}

func (r submoduleSyncRepos) capture() SubmoduleSnapshot {
	r.t.Helper()
	snapshot, err := r.commands().CaptureSubmodules()
	branchPushRequireNoError(r.t, err)
	return snapshot
}

func (r submoduleSyncRepos) checkout(branch string) SubmoduleFollowResult {
	r.t.Helper()
	snapshot := r.capture()
	gitTest(r.t, r.root, "checkout", "-q", branch)
	return r.commands().FollowSubmodules(snapshot, nil)
}

func requireSubmoduleAt(t *testing.T, dir, branch, oid string) {
	t.Helper()
	assert.Equal(t, oid, gitTest(t, dir, "rev-parse", "HEAD"))
	assert.Equal(t, branch, gitTest(t, dir, "branch", "--show-current"))
}

func TestSubmoduleSnapshot(t *testing.T) {
	t.Run("no .gitmodules", func(t *testing.T) {
		submoduleSyncEnvironment(t)
		root := initHistoricalRepo(t)
		snapshot, err := NewSubmoduleCommands(branchSyncTestCommands(t, root).GitCommon).CaptureSubmodules()
		branchPushRequireNoError(t, err)
		assert.Empty(t, snapshot)
	})

	for _, tc := range []struct {
		name   string
		setup  func(r submoduleSyncRepos)
		branch string
		ahead  bool
		inSync bool
		absent bool
	}{
		{name: "in sync on a branch", setup: func(submoduleSyncRepos) {}, branch: "main", inSync: true},
		{name: "detached", setup: func(r submoduleSyncRepos) {
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
		}, inSync: true},
		{name: "ahead", setup: func(r submoduleSyncRepos) {
			gitTest(r.t, r.sub, "commit", "-q", "--allow-empty", "-m", "ahead")
		}, branch: "main", ahead: true},
		{name: "not checked out", setup: func(r submoduleSyncRepos) {
			gitTest(r.t, r.root, "submodule", "deinit", "-q", "-f", "sub")
		}, absent: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			tc.setup(r)
			snapshot := r.capture()
			if tc.absent {
				assert.Empty(t, snapshot)
				return
			}
			head := gitTest(t, r.sub, "rev-parse", "HEAD")
			assert.Equal(t, tc.ahead, head != r.base)
			assert.Equal(t, SubmoduleSnapshot{{Path: "sub", Recorded: r.base, Head: head, Branch: tc.branch, name: "sub"}}, snapshot)
			assert.Equal(t, tc.inSync, snapshot[0].InSync())
		})
	}

	t.Run("conflicted", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		index := exec.Command("git", "-C", r.root, "update-index", "--index-info")
		index.Stdin = strings.NewReader("0 " + strings.Repeat("0", 40) + "\tsub\n160000 " + r.base + " 2\tsub\n")
		branchPushRequireNoError(t, index.Run())
		snapshot := r.capture()
		if !assert.Len(t, snapshot, 1) {
			return
		}
		assert.Empty(t, snapshot[0].Recorded)
		assert.False(t, snapshot[0].InSync())
	})
}

func TestSubmoduleFollowAndReturn(t *testing.T) {
	r := newSubmoduleSyncRepos(t)
	next := r.publish("main", "next")
	r.fetch()
	r.parentBranch("next", next)

	assert.Equal(t, SubmoduleFollowResult{Moved: []string{"sub"}}, r.checkout("next"))
	requireSubmoduleAt(t, r.sub, "main", next)

	// main cannot be rewound to the older commit.
	assert.Equal(t, SubmoduleFollowResult{Moved: []string{"sub"}}, r.checkout("main"))
	requireSubmoduleAt(t, r.sub, "", r.base)
	assert.Equal(t, next, gitTest(t, r.sub, "rev-parse", "main"))

	assert.Equal(t, SubmoduleFollowResult{Moved: []string{"sub"}}, r.checkout("next"))
	requireSubmoduleAt(t, r.sub, "main", next)
}

func TestSubmoduleFollow(t *testing.T) {
	moved := SubmoduleFollowResult{Moved: []string{"sub"}}
	// publishTarget records a new commit of the given branch in the parent
	// branch "target".
	publishTarget := func(r submoduleSyncRepos, branch string) string {
		oid := r.publish(branch, "next")
		r.fetch()
		r.parentBranch("target", oid)
		return oid
	}
	// releaseBranch is a local branch at the recorded commit-to-be, which
	// neither the previous branch nor the default one reaches.
	releaseTarget := func(r submoduleSyncRepos) string {
		oid := publishTarget(r, "release")
		gitTest(r.t, r.sub, "branch", "--track", "release", "origin/release")
		return oid
	}
	setGitmodulesBranch := func(r submoduleSyncRepos, branch string) {
		gitTest(r.t, r.root, "config", "--file", ".gitmodules", "submodule.sub.branch", branch)
	}

	for _, tc := range []struct {
		name  string
		setup func(r submoduleSyncRepos) string
		// want is the result, branch the submodule's branch afterwards, and
		// stays whether it keeps the base commit.
		want   SubmoduleFollowResult
		branch string
		stays  bool
	}{
		{name: "only on a feature branch", setup: func(r submoduleSyncRepos) string {
			return publishTarget(r, "feature")
		}, want: moved},
		{name: "branch from .gitmodules", setup: func(r submoduleSyncRepos) string {
			oid := releaseTarget(r)
			setGitmodulesBranch(r, "release")
			return oid
		}, want: moved, branch: "release"},
		{name: "configuration overrides .gitmodules", setup: func(r submoduleSyncRepos) string {
			oid := releaseTarget(r)
			setGitmodulesBranch(r, "main")
			gitTest(r.t, r.root, "config", "submodule.sub.branch", "release")
			return oid
		}, want: moved, branch: "release"},
		{name: "the parent's branch name", setup: func(r submoduleSyncRepos) string {
			oid := publishTarget(r, "target")
			gitTest(r.t, r.sub, "branch", "--track", "target", "origin/target")
			setGitmodulesBranch(r, ".")
			return oid
		}, want: moved, branch: "target"},
		{name: "default branch", setup: func(r submoduleSyncRepos) string {
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
			return publishTarget(r, "main")
		}, want: moved, branch: "main"},
		{name: "default branch of the only remote", setup: func(r submoduleSyncRepos) string {
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
			gitTest(r.t, r.sub, "remote", "rename", "origin", "elsewhere")
			return publishTarget(r, "main")
		}, want: moved, branch: "main"},
		{name: "branch at the commit needs no upstream", setup: func(r submoduleSyncRepos) string {
			oid := publishTarget(r, "release")
			gitTest(r.t, r.sub, "branch", "--no-track", "release", oid)
			setGitmodulesBranch(r, "release")
			return oid
		}, want: moved, branch: "release"},
		{name: "fast-forward needs an upstream", setup: func(r submoduleSyncRepos) string {
			gitTest(r.t, r.sub, "branch", "--unset-upstream", "main")
			return publishTarget(r, "main")
		}, want: moved},
		{name: "fast-forward needs the upstream to have the commit", setup: func(r submoduleSyncRepos) string {
			oid := publishTarget(r, "feature")
			setGitmodulesBranch(r, "main")
			return oid
		}, want: moved},
		{name: "branch in another worktree", setup: func(r submoduleSyncRepos) string {
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
			gitTest(r.t, r.sub, "worktree", "add", "-q", filepath.Join(r.dir, "linked"), "main")
			return publishTarget(r, "main")
		}, want: moved},
		{name: "commit missing locally", setup: func(r submoduleSyncRepos) string {
			oid := r.publish("main", "next")
			// Recorded without the submodule fetching it.
			r.parentBranch("target", oid)
			return oid
		}, want: moved, branch: "main"},
		{name: "already moved by the operation", setup: func(r submoduleSyncRepos) string {
			oid := publishTarget(r, "main")
			gitTest(r.t, r.root, "config", "submodule.recurse", "true")
			return oid
		}, want: SubmoduleFollowResult{}, branch: "main"},
		{name: "update none", setup: func(r submoduleSyncRepos) string {
			publishTarget(r, "main")
			gitTest(r.t, r.root, "config", "submodule.sub.update", "none")
			return r.base
		}, want: SubmoduleFollowResult{}, branch: "main", stays: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			want := tc.setup(r)
			mainBefore := gitTest(t, r.sub, "rev-parse", "main")

			assert.Equal(t, tc.want, r.checkout("target"))
			requireSubmoduleAt(t, r.sub, tc.branch, want)
			if tc.branch != "main" {
				assert.Equal(t, mainBefore, gitTest(t, r.sub, "rev-parse", "main"))
			}
		})
	}
}

// A submodule that is not at its recorded commit is left alone, and the reason
// names the commits that tell it apart from the recorded one.
func TestSubmoduleFollowLeftAloneReasons(t *testing.T) {
	publishTarget := func(r submoduleSyncRepos, branch string) string {
		oid := r.publish(branch, "next")
		r.fetch()
		r.parentBranch("target", oid)
		return oid
	}

	t.Run("at another commit", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		recorded := publishTarget(r, "main")
		gitTest(t, r.sub, "reset", "-q", "--hard", r.base)
		gitTest(t, r.sub, "commit", "-q", "--allow-empty", "-m", "ahead")
		ahead := gitTest(t, r.sub, "rev-parse", "HEAD")

		result := r.checkout("target")
		assert.Empty(t, result.Moved)
		assert.Empty(t, result.Failed)
		assert.Equal(t, []SubmoduleLeftAlone{{
			Path: "sub", Reason: SubmoduleLeftAloneElsewhere, Head: ahead, Recorded: recorded,
			Counted: true, Ahead: 1, Behind: 1,
		}}, result.LeftAlone)
		requireSubmoduleAt(t, r.sub, "main", ahead)
	})

	t.Run("a submodule inside is not at its recorded commit", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		gitTest(t, inner, "commit", "-q", "--allow-empty", "-m", "inner ahead")
		recorded := publishTarget(r, "main")

		result := r.checkout("target")
		assert.Empty(t, result.Moved)
		assert.Empty(t, result.Failed)
		if assert.Len(t, result.LeftAlone, 1) {
			left := result.LeftAlone[0]
			assert.Equal(t, SubmoduleLeftAloneInside, left.Reason)
			assert.Equal(t, "sub/inner", left.Inner)
			assert.Equal(t, recorded, left.Recorded)
		}
	})
}

func TestSubmoduleFollowKeepsUpstreamConfiguration(t *testing.T) {
	for _, autoSetupMerge := range []string{"always", "inherit"} {
		t.Run(autoSetupMerge, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			gitTest(t, r.sub, "config", "branch.autoSetupMerge", autoSetupMerge)
			next := r.publish("main", "next")
			r.parentBranch("target", next)
			before := gitTest(t, r.sub, "config", "--get-regexp", `^branch\.`)

			r.checkout("target")
			requireSubmoduleAt(t, r.sub, "main", next)
			assert.Equal(t, before, gitTest(t, r.sub, "config", "--get-regexp", `^branch\.`))
		})
	}
}

func TestSubmoduleFollowUncommittedChanges(t *testing.T) {
	for _, tc := range []struct {
		name, file string
		fails      bool
	}{
		{name: "in the way", file: "file", fails: true},
		{name: "elsewhere", file: "other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			next := r.publish("main", "file")
			r.fetch()
			r.parentBranch("target", next)
			dirty := filepath.Join(r.sub, tc.file)
			writeTestFile(t, dirty, []byte("dirty\n"), 0o644)

			result := r.checkout("target")
			content, err := os.ReadFile(dirty)
			branchPushRequireNoError(t, err)
			assert.Equal(t, "dirty\n", string(content))
			if tc.fails {
				if !assert.Len(t, result.Failed, 1) {
					return
				}
				assert.Equal(t, "sub", result.Failed[0].Path)
				assert.ErrorContains(t, result.Failed[0].Err, "file")
				assert.Empty(t, result.Moved)
				requireSubmoduleAt(t, r.sub, "main", r.base)
			} else {
				assert.Equal(t, SubmoduleFollowResult{Moved: []string{"sub"}}, result)
				requireSubmoduleAt(t, r.sub, "main", next)
			}
		})
	}
}

func TestSubmoduleFollowFailureDoesNotStopOthers(t *testing.T) {
	r := newSubmoduleSyncRepos(t)
	gitTest(t, r.root, "submodule", "add", "-q", r.bare, "zz")
	gitTest(t, r.root, "commit", "-qm", "add second")
	next := r.publish("main", "file")
	r.parentBranch("target", next)
	gitTest(t, r.root, "checkout", "-q", "target")
	gitTest(t, r.root, "update-index", "--cacheinfo", "160000,"+next+",zz")
	gitTest(t, r.root, "commit", "-qm", "zz too")
	gitTest(t, r.root, "checkout", "-q", "main")
	writeTestFile(t, filepath.Join(r.sub, "file"), []byte("dirty\n"), 0o644)

	result := r.checkout("target")
	if !assert.Len(t, result.Failed, 1) {
		return
	}
	assert.Equal(t, "sub", result.Failed[0].Path)
	assert.Equal(t, []string{"zz"}, result.Moved)
	requireSubmoduleAt(t, filepath.Join(r.root, "zz"), "main", next)
}

// addNested gives the submodule its own submodule "inner", records that in the
// parent, and returns the nested directory and its base commit.
func (r submoduleSyncRepos) addNested() (string, string) {
	r.t.Helper()
	inner, bare := r.newLibrary("inner")
	gitTest(r.t, r.lib, "submodule", "add", "-q", bare, "inner")
	gitTest(r.t, r.lib, "commit", "-qm", "add inner")
	gitTest(r.t, r.lib, "push", "-q", "origin", "main")
	gitTest(r.t, r.sub, "pull", "-q")
	gitTest(r.t, r.sub, "submodule", "update", "-q", "--init")
	gitTest(r.t, r.root, "commit", "-qam", "record nested")
	dir := filepath.Join(r.sub, "inner")
	gitTest(r.t, dir, "checkout", "-q", "main")
	return dir, gitTest(r.t, inner, "rev-parse", "HEAD")
}

// publishNested publishes a commit of inner and one of lib recording it.
func (r submoduleSyncRepos) publishNested() (string, string) {
	r.t.Helper()
	inner := filepath.Join(r.dir, "inner")
	nested := branchPlacementTestCommit(r.t, inner, "file", "next\n", "inner next")
	gitTest(r.t, inner, "push", "-q", "origin", "main")
	gitTest(r.t, r.lib, "update-index", "--cacheinfo", "160000,"+nested+",inner")
	gitTest(r.t, r.lib, "commit", "-qm", "record inner")
	gitTest(r.t, r.lib, "push", "-q", "origin", "main")
	return gitTest(r.t, r.lib, "rev-parse", "HEAD"), nested
}

func TestSubmoduleNested(t *testing.T) {
	t.Run("snapshot out of sync below", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		assert.True(t, r.capture()[0].InSync())
		gitTest(t, inner, "commit", "-q", "--allow-empty", "-m", "ahead")

		snapshot := r.capture()
		if !assert.Len(t, snapshot[0].Submodules, 1) {
			return
		}
		assert.Equal(t, "sub/inner", snapshot[0].Submodules[0].Path)
		assert.Equal(t, snapshot[0].Recorded, snapshot[0].Head)
		assert.False(t, snapshot[0].InSync())
	})

	t.Run("follows", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		next, nested := r.publishNested()
		r.parentBranch("target", next)

		assert.Equal(t, SubmoduleFollowResult{Moved: []string{"sub"}}, r.checkout("target"))
		requireSubmoduleAt(t, r.sub, "main", next)
		requireSubmoduleAt(t, inner, "main", nested)
	})

	t.Run("update in its own parent", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, base := r.addNested()
		gitTest(t, r.sub, "submodule", "deinit", "-q", "-f", "inner")
		config := &models.SubmoduleConfig{Name: "inner", Path: "inner", ParentModule: &models.SubmoduleConfig{Name: "sub", Path: "sub"}}

		inspection, err := r.commands().InspectSubmoduleUpdate(config, SubmoduleInIndex)
		branchPushRequireNoError(t, err)
		assert.Equal(t, SubmoduleUpdateInspection{Recorded: base, Differs: true}, inspection)

		branchPushRequireNoError(t, r.commands().UpdateToRecorded(config, true, nil))
		requireSubmoduleAt(t, inner, "main", base)
	})
}

func TestSubmoduleUpdateInspection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(r submoduleSyncRepos, want *SubmoduleUpdateInspection)
	}{
		{name: "clean", setup: func(submoduleSyncRepos, *SubmoduleUpdateInspection) {}},
		{name: "untracked", setup: func(r submoduleSyncRepos, want *SubmoduleUpdateInspection) {
			gitTest(r.t, r.sub, "config", "status.showUntrackedFiles", "no")
			writeTestFile(r.t, filepath.Join(r.sub, "new"), []byte("new\n"), 0o644)
			want.Dirty = true
		}},
		{name: "modified", setup: func(r submoduleSyncRepos, want *SubmoduleUpdateInspection) {
			writeTestFile(r.t, filepath.Join(r.sub, "file"), []byte("dirty\n"), 0o644)
			want.Dirty = true
		}},
		{name: "ahead on a branch", setup: func(r submoduleSyncRepos, want *SubmoduleUpdateInspection) {
			gitTest(r.t, r.sub, "commit", "-q", "--allow-empty", "-m", "ahead")
			want.Head, want.Differs = gitTest(r.t, r.sub, "rev-parse", "HEAD"), true
		}},
		{name: "commits on no branch", setup: func(r submoduleSyncRepos, want *SubmoduleUpdateInspection) {
			gitTest(r.t, r.sub, "checkout", "-q", "--detach")
			gitTest(r.t, r.sub, "commit", "-q", "--allow-empty", "-m", "one")
			gitTest(r.t, r.sub, "commit", "-q", "--allow-empty", "-m", "two")
			want.Head, want.Differs = gitTest(r.t, r.sub, "rev-parse", "HEAD"), true
			want.LeftBehind = []SubmoduleLeftBehind{{Path: "sub", Count: 2}}
		}},
		{name: "missing recorded commit", setup: func(r submoduleSyncRepos, want *SubmoduleUpdateInspection) {
			want.Recorded = r.publish("main", "next")
			gitTest(r.t, r.root, "update-index", "--cacheinfo", "160000,"+want.Recorded+",sub")
			want.Subject, want.Differs = "", true
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			want := SubmoduleUpdateInspection{Recorded: r.base, Subject: "lib base", Head: r.base}
			tc.setup(r, &want)
			got, err := r.commands().InspectSubmoduleUpdate(&models.SubmoduleConfig{Name: "sub", Path: "sub"}, SubmoduleInIndex)
			branchPushRequireNoError(t, err)
			assert.Equal(t, want, got)
		})
	}
}

func TestSubmoduleInspectionAgainstHead(t *testing.T) {
	config := &models.SubmoduleConfig{Name: "sub", Path: "sub"}

	t.Run("staged commit", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		gitTest(t, r.sub, "checkout", "-q", "--detach")
		gitTest(t, r.sub, "commit", "-q", "--allow-empty", "-m", "staged")
		head := gitTest(t, r.sub, "rev-parse", "HEAD")
		gitTest(t, r.root, "add", "sub")

		index, err := r.commands().InspectSubmoduleUpdate(config, SubmoduleInIndex)
		branchPushRequireNoError(t, err)
		assert.Equal(t, SubmoduleUpdateInspection{Recorded: head, Subject: "staged", Head: head}, index)

		committed, err := r.commands().InspectSubmoduleUpdate(config, SubmoduleInHead)
		branchPushRequireNoError(t, err)
		assert.Equal(t, SubmoduleUpdateInspection{
			Recorded: r.base, Subject: "lib base", Head: head, Differs: true, Staged: true,
			LeftBehind: []SubmoduleLeftBehind{{Path: "sub", Count: 1}},
		}, committed)
	})

	t.Run("not in HEAD", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		gitTest(t, r.root, "mv", "sub", "moved")

		_, err := r.commands().InspectSubmoduleUpdate(&models.SubmoduleConfig{Name: "sub", Path: "moved"}, SubmoduleInHead)
		assert.ErrorContains(t, err, "no single commit is recorded")
	})
}

func TestSubmoduleInspectionBelow(t *testing.T) {
	config := &models.SubmoduleConfig{Name: "sub", Path: "sub"}
	commitDetached := func(t *testing.T, dir string) {
		t.Helper()
		gitTest(t, dir, "checkout", "-q", "--detach")
		gitTest(t, dir, "commit", "-q", "--allow-empty", "-m", "local")
	}
	inspect := func(t *testing.T, r submoduleSyncRepos) []SubmoduleLeftBehind {
		t.Helper()
		got, err := r.commands().InspectSubmoduleUpdate(config, SubmoduleInIndex)
		branchPushRequireNoError(t, err)
		return got.LeftBehind
	}

	t.Run("moves back below a submodule that stays", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		commitDetached(t, inner)
		assert.Equal(t, []SubmoduleLeftBehind{{Path: "sub/inner", Count: 1}}, inspect(t, r))
	})

	t.Run("stays where it is recorded", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		commitDetached(t, inner)
		gitTest(t, r.sub, "commit", "-qam", "record local")
		gitTest(t, r.root, "commit", "-qam", "record local below")
		assert.Empty(t, inspect(t, r))
	})

	for _, fetched := range []bool{false, true} {
		t.Run(fmt.Sprintf("both move, fetched %v", fetched), func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			inner, _ := r.addNested()
			commitDetached(t, inner)
			gitTest(t, r.sub, "checkout", "-q", "--detach")
			gitTest(t, r.sub, "commit", "-qam", "record local")
			gitTest(t, r.root, "commit", "-qam", "record local below")
			next, _ := r.publishNested()
			if fetched {
				r.fetch()
			}
			gitTest(t, r.root, "update-index", "--cacheinfo", "160000,"+next+",sub")
			assert.Equal(t, []SubmoduleLeftBehind{{Path: "sub", Count: 1}, {Path: "sub/inner", Count: 1}}, inspect(t, r))
		})
	}
}

func TestSubmoduleRejectOperation(t *testing.T) {
	r := newSubmoduleSyncRepos(t)
	config := &models.SubmoduleConfig{Name: "sub", Path: "sub"}
	branchPushRequireNoError(t, r.commands().RejectSubmoduleOperation(config))

	gitTest(t, r.sub, "checkout", "-q", "--detach")
	startSubmoduleMerge(t, r.sub)
	assert.Error(t, r.commands().RejectSubmoduleOperation(config))
}

func TestSubmoduleUpdateToRecordedUsesTheCurrentBranch(t *testing.T) {
	r := newSubmoduleSyncRepos(t)
	next := r.publish("release", "next")
	r.fetch()
	gitTest(t, r.sub, "checkout", "-q", "-b", "topic", "--track", "origin/release")
	gitTest(t, r.sub, "reset", "-q", "--hard", r.base)
	gitTest(t, r.root, "update-index", "--cacheinfo", "160000,"+next+",sub")

	branchPushRequireNoError(t, r.commands().UpdateToRecorded(&models.SubmoduleConfig{Name: "sub", Path: "sub"}, false, nil))
	requireSubmoduleAt(t, r.sub, "topic", next)
}

// startSubmoduleMerge leaves a resolved, uncommitted merge on the detached HEAD of dir
// and returns a check that it is still there.
func startSubmoduleMerge(t *testing.T, dir string) func() {
	t.Helper()
	head := gitTest(t, dir, "rev-parse", "HEAD")
	gitTest(t, dir, "checkout", "-q", "-b", "side")
	branchPlacementTestCommit(t, dir, "merged", "merged\n", "side")
	gitTest(t, dir, "checkout", "-q", "--detach", head)
	gitTest(t, dir, "merge", "-q", "--no-ff", "--no-commit", "side")
	mergeHead := gitTest(t, dir, "rev-parse", "MERGE_HEAD")
	return func() {
		t.Helper()
		assert.Equal(t, mergeHead, gitTest(t, dir, "rev-parse", "MERGE_HEAD"))
		requireSubmoduleAt(t, dir, "", head)
	}
}

func requireSubmoduleFailure(t *testing.T, result SubmoduleFollowResult, message string) {
	t.Helper()
	assert.Empty(t, result.Moved)
	assert.Empty(t, result.LeftAlone)
	if assert.Len(t, result.Failed, 1) {
		assert.Equal(t, "sub", result.Failed[0].Path)
		assert.ErrorContains(t, result.Failed[0].Err, message)
	}
}

func TestSubmoduleOperationInProgress(t *testing.T) {
	config := &models.SubmoduleConfig{Name: "sub", Path: "sub"}

	t.Run("follow does not update", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		r.parentBranch("target", r.publish("main", "next"))
		gitTest(t, r.sub, "checkout", "-q", "--detach")
		check := startSubmoduleMerge(t, r.sub)

		requireSubmoduleFailure(t, r.checkout("target"), "merge is in progress")
		check()
	})

	t.Run("follow does not attach", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		next := r.publish("main", "next")
		r.fetch()
		r.parentBranch("target", next)
		gitTest(t, r.sub, "checkout", "-q", "--detach", next)
		check := startSubmoduleMerge(t, r.sub)

		assert.Equal(t, SubmoduleFollowResult{}, r.checkout("target"))
		check()
	})

	t.Run("explicit update", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		gitTest(t, r.sub, "checkout", "-q", "--detach")
		check := startSubmoduleMerge(t, r.sub)

		// Only attaching would be left to do.
		assert.NoError(t, r.commands().UpdateToRecorded(config, false, nil))
		check()

		gitTest(t, r.root, "update-index", "--cacheinfo", "160000,"+r.publish("main", "next")+",sub")
		assert.ErrorContains(t, r.commands().UpdateToRecorded(config, false, nil), "merge is in progress")
		check()
	})

	t.Run("below the submodule", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		next, _ := r.publishNested()
		r.parentBranch("target", next)
		gitTest(t, inner, "checkout", "-q", "--detach")
		check := startSubmoduleMerge(t, inner)

		requireSubmoduleFailure(t, r.checkout("target"), "sub/inner while a merge")
		check()
		requireSubmoduleAt(t, r.sub, "main", gitTest(t, r.root, "rev-parse", "main:sub"))
	})
}

func TestSubmoduleFollowKeepsCommitsOnNoBranch(t *testing.T) {
	for _, contained := range []bool{false, true} {
		t.Run(fmt.Sprintf("contained in the new commit %v", contained), func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			gitTest(t, r.sub, "checkout", "-q", "--detach")
			gitTest(t, r.sub, "commit", "-q", "--allow-empty", "-m", "local")
			local := gitTest(t, r.sub, "rev-parse", "HEAD")
			gitTest(t, r.root, "commit", "-qam", "record local")
			var next string
			if contained {
				gitTest(t, r.sub, "commit", "-q", "--allow-empty", "-m", "on top")
				next = gitTest(t, r.sub, "rev-parse", "HEAD")
				gitTest(t, r.sub, "checkout", "-q", local)
			} else {
				next = r.publish("main", "next")
				r.fetch()
			}
			r.parentBranch("target", next)

			result := r.checkout("target")
			if contained {
				assert.Equal(t, SubmoduleFollowResult{Moved: []string{"sub"}}, result)
				requireSubmoduleAt(t, r.sub, "", next)
			} else {
				requireSubmoduleFailure(t, result, "commits on no branch; create a branch")
				requireSubmoduleAt(t, r.sub, "", local)
			}
		})
	}

	for _, fetched := range []bool{false, true} {
		t.Run(fmt.Sprintf("below the submodule, fetched %v", fetched), func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			inner, _ := r.addNested()
			gitTest(t, inner, "checkout", "-q", "--detach")
			gitTest(t, inner, "commit", "-q", "--allow-empty", "-m", "local")
			local := gitTest(t, inner, "rev-parse", "HEAD")
			gitTest(t, r.sub, "commit", "-qam", "record local")
			gitTest(t, r.root, "commit", "-qam", "record local below")
			next, _ := r.publishNested()
			if fetched {
				r.fetch()
			}
			r.parentBranch("target", next)

			requireSubmoduleFailure(t, r.checkout("target"), "sub/inner has commits on no branch")
			requireSubmoduleAt(t, inner, "", local)
		})
	}
}

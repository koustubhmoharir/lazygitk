package git_commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/stretchr/testify/assert"
)

func (r submoduleSyncRepos) inspectNuke() SubmoduleResetPlan {
	r.t.Helper()
	plan, err := r.commands().InspectSubmoduleNuke()
	branchPushRequireNoError(r.t, err)
	return plan
}

func TestSubmoduleResetPlan(t *testing.T) {
	t.Run("clean", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		assert.Equal(t, SubmoduleResetPlan{HasSubmodules: true, Restored: []string{"sub"}}, r.inspectNuke())
	})

	t.Run("staged removal and uncommitted changes", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		writeTestFile(t, filepath.Join(r.sub, "untracked"), []byte("new\n"), 0o644)
		gitTest(t, r.root, "rm", "-q", "--cached", "sub")
		gitTest(t, r.root, "config", "-f", ".gitmodules", "--remove-section", "submodule.sub")

		assert.Equal(t, SubmoduleResetPlan{
			HasSubmodules: true, Changed: []string{"sub"}, Restored: []string{"sub"},
			SubmoduleRestore: SubmoduleRestore{Stash: []string{"sub"}},
		}, r.inspectNuke())
	})

	t.Run("nested staged commit", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		gitTest(t, inner, "checkout", "-q", "--detach")
		gitTest(t, inner, "commit", "-q", "--allow-empty", "-m", "local")
		gitTest(t, r.sub, "add", "inner")

		want := SubmoduleRestore{
			Unstage:    []SubmoduleStagedCommits{{Path: "sub", Submodules: []string{"inner"}}},
			LeftBehind: []SubmoduleLeftBehind{{Path: "sub/inner", Count: 1}},
		}
		assert.Equal(t, want, r.inspectNuke().SubmoduleRestore)

		inspection, err := r.commands().InspectSubmoduleUpdate(&models.SubmoduleConfig{Name: "sub", Path: "sub"}, SubmoduleInHead)
		branchPushRequireNoError(t, err)
		assert.Equal(t, want.Unstage, inspection.Unstage)
		assert.Equal(t, want.LeftBehind, inspection.LeftBehind)
		assert.False(t, inspection.Dirty)
	})

	t.Run("dirty below a dirty submodule", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		writeTestFile(t, filepath.Join(inner, "file"), []byte("dirty\n"), 0o644)
		writeTestFile(t, filepath.Join(r.sub, "file"), []byte("dirty\n"), 0o644)
		assert.Equal(t, []string{"sub/inner", "sub"}, r.inspectNuke().Stash)
	})

	t.Run("new submodule", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		gitTest(t, r.root, "submodule", "add", "-q", r.bare, "libs/new")
		writeTestFile(t, filepath.Join(r.root, "libs", "new", "untracked"), []byte("new\n"), 0o644)
		plan := r.inspectNuke()
		assert.Equal(t, []string{"libs/new"}, plan.New)
		assert.Empty(t, plan.Stash)
	})

	t.Run("moved submodule", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		gitTest(t, r.root, "mv", "sub", "moved")
		assert.Equal(t, SubmoduleResetPlan{
			HasSubmodules: true, Changed: []string{"moved"},
			SubmoduleRestore: SubmoduleRestore{New: []string{"moved"}},
		}, r.inspectNuke())
	})

	for name, tracked := range map[string]string{
		"where HEAD has a file":      "new",
		"where HEAD has a directory": "new/file",
		"below a file of HEAD":       "libs",
	} {
		t.Run("new submodule "+name, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			location := "new"
			if tracked == "libs" {
				location = "libs/new"
			}
			branchPushRequireNoError(t, os.MkdirAll(filepath.Dir(filepath.Join(r.root, tracked)), 0o755))
			branchPlacementTestCommit(t, r.root, tracked, "tracked\n", "tracked")
			gitTest(t, r.root, "rm", "-rq", tracked)
			gitTest(t, r.root, "submodule", "add", "-q", r.bare, location)

			_, err := r.commands().InspectSubmoduleNuke()
			var way *SubmoduleInTheWay
			if assert.ErrorAs(t, err, &way) {
				assert.Equal(t, location, way.Path)
				// A directory of HEAD is where the file is, and a file is above the submodule.
				assert.Equal(t, map[string]string{"new/file": "new", "libs": "libs", "new": "new"}[tracked], way.At)
				assert.Equal(t, tracked == "new" || tracked == "libs", way.IsFile)
			}
		})
	}

	t.Run("operation in a submodule to be stashed", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		gitTest(t, r.sub, "checkout", "-q", "--detach")
		startSubmoduleMerge(t, r.sub)
		_, err := r.commands().InspectSubmoduleNuke()
		assert.ErrorContains(t, err, "while a merge is in progress")
	})
}

func TestSubmoduleResetToTarget(t *testing.T) {
	// The parent's branch old records the submodule at base, main at next.
	setup := func(t *testing.T) (submoduleSyncRepos, string) {
		t.Helper()
		r := newSubmoduleSyncRepos(t)
		next := r.publish("next", "file")
		r.fetch()
		gitTest(t, r.root, "branch", "old")
		gitTest(t, r.sub, "checkout", "-q", "--detach", next)
		gitTest(t, r.root, "commit", "-qam", "move sub")
		return r, next
	}
	inspect := func(t *testing.T, r submoduleSyncRepos, target string) SubmoduleResetPlan {
		t.Helper()
		plan, err := r.commands().InspectSubmoduleReset(gitTest(t, r.root, "rev-parse", target))
		branchPushRequireNoError(t, err)
		return plan
	}

	t.Run("clean in step", func(t *testing.T) {
		r, _ := setup(t)
		assert.Equal(t, SubmoduleResetPlan{HasSubmodules: true, Restored: []string{"sub"}}, inspect(t, r, "old"))
	})

	t.Run("dirty in step stays when kept", func(t *testing.T) {
		r, next := setup(t)
		writeTestFile(t, filepath.Join(r.sub, "untracked"), []byte("new\n"), 0o644)
		plan := inspect(t, r, "old")
		assert.Equal(t, []string{"sub"}, plan.Changed)
		assert.Equal(t, []string{"sub"}, plan.Stash)

		snapshot := r.capture().Keeping(plan.Changed)
		gitTest(t, r.root, "reset", "-q", "--hard", "--no-recurse-submodules", "old")
		result := r.commands().FollowSubmodules(snapshot, nil)
		assert.Empty(t, result.Moved)
		assert.Empty(t, result.Failed)
		if assert.Len(t, result.LeftAlone, 1) {
			assert.Equal(t, "sub", result.LeftAlone[0].Path)
			assert.Equal(t, SubmoduleLeftAloneKept, result.LeftAlone[0].Reason)
		}
		assert.Equal(t, next, gitTest(t, r.sub, "rev-parse", "HEAD"))
		assert.FileExists(t, filepath.Join(r.sub, "untracked"))
	})

	t.Run("changes below keep the submodule above", func(t *testing.T) {
		r := newSubmoduleSyncRepos(t)
		inner, _ := r.addNested()
		writeTestFile(t, filepath.Join(inner, "file"), []byte("dirty\n"), 0o644)
		plan := inspect(t, r, "HEAD")
		assert.Equal(t, []string{"sub/inner"}, plan.Changed)
		assert.True(t, r.capture().Keeping(plan.Changed)[0].kept)
	})

	t.Run("target without the submodule", func(t *testing.T) {
		r, _ := setup(t)
		gitTest(t, r.root, "checkout", "-q", "--orphan", "none")
		gitTest(t, r.root, "rm", "-rqf", "--cached", ".")
		gitTest(t, r.root, "commit", "-qm", "none", "--allow-empty")
		gitTest(t, r.root, "checkout", "-qf", "main")
		writeTestFile(t, filepath.Join(r.sub, "file"), []byte("dirty\n"), 0o644)
		assert.Equal(t, SubmoduleResetPlan{
			HasSubmodules: true, Changed: []string{"sub"}, Removed: []string{"sub"},
		}, inspect(t, r, "none"))
	})

	// The folder is left behind by a reset to before the submodule was added,
	// and a recursing reset would force it.
	t.Run("only the target has the submodule", func(t *testing.T) {
		r, _ := setup(t)
		main := gitTest(t, r.root, "rev-parse", "HEAD")
		gitTest(t, r.root, "checkout", "-q", "--orphan", "none")
		gitTest(t, r.root, "rm", "-rqf", "--cached", ".")
		gitTest(t, r.root, "commit", "-qm", "none", "--allow-empty")
		assert.Equal(t, SubmoduleResetPlan{HasSubmodules: true}, inspect(t, r, main))
	})

	for _, content := range []string{"sub", "sub/inside"} {
		t.Run("target has "+content+" where the submodule is", func(t *testing.T) {
			r, _ := setup(t)
			gitTest(t, r.root, "checkout", "-q", "-b", "replaced")
			gitTest(t, r.root, "rm", "-q", "--cached", "sub")
			blob := gitTest(t, r.root, "hash-object", "-w", ".gitmodules")
			gitTest(t, r.root, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+content)
			gitTest(t, r.root, "commit", "-qm", "replaced")
			gitTest(t, r.root, "checkout", "-qf", "main")

			_, err := r.commands().InspectSubmoduleReset(gitTest(t, r.root, "rev-parse", "replaced"))
			assert.ErrorContains(t, err, "where submodule sub is checked out")
		})
	}

	t.Run("operation in progress blocks only the stash", func(t *testing.T) {
		r, _ := setup(t)
		gitTest(t, r.sub, "checkout", "-q", "--detach")
		startSubmoduleMerge(t, r.sub)
		plan := inspect(t, r, "old")
		assert.ErrorContains(t, plan.Blocked, "while a merge is in progress")
		assert.Equal(t, []string{"sub"}, plan.Changed)
	})
}

// Git deletes a nested submodule's folder, its own .git directory and all, for
// a file in the commit that it checks out, and writes into it for a directory.
func TestSubmoduleNestedFolderInTheWay(t *testing.T) {
	for _, content := range []string{"inner", "inner/added"} {
		t.Run(content, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			inner, _ := r.addNested()
			old := gitTest(t, r.sub, "rev-parse", "HEAD")

			// Published, but not fetched by the submodule yet.
			gitTest(t, r.lib, "rm", "-q", "--cached", "inner")
			blob := gitTest(t, r.lib, "hash-object", "-w", "file")
			gitTest(t, r.lib, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+content)
			gitTest(t, r.lib, "commit", "-qm", "replace inner")
			gitTest(t, r.lib, "push", "-q", "origin", "main")
			replacing := gitTest(t, r.lib, "rev-parse", "HEAD")
			gitTest(t, r.root, "update-index", "--cacheinfo", "160000,"+replacing+",sub")

			config := &models.SubmoduleConfig{Name: "sub", Path: "sub"}
			err := r.commands().UpdateToRecorded(config, false, nil)
			assert.ErrorContains(t, err, "where submodule sub/inner is checked out")
			assert.Equal(t, old, gitTest(t, r.sub, "rev-parse", "HEAD"))
			assert.FileExists(t, filepath.Join(inner, "file"))
			assert.Equal(t, replacing, gitTest(t, r.sub, "rev-parse", "origin/main"), "fetched to look at it")

			// Now that the commit is here, the inspections say so beforehand.
			gitTest(t, r.root, "commit", "-qm", "record replacing")
			_, err = r.commands().InspectSubmoduleNuke()
			var way *SubmoduleInTheWay
			if assert.ErrorAs(t, err, &way) {
				assert.Equal(t, "sub/inner", way.Path)
				assert.Equal(t, "sub/inner", way.At)
				assert.Equal(t, "replace inner", way.Subject)
			}

			writeTestFile(t, filepath.Join(r.sub, "untracked"), []byte("new\n"), 0o644)
			plan, err := r.commands().InspectSubmoduleReset(gitTest(t, r.root, "rev-parse", "HEAD"))
			branchPushRequireNoError(t, err)
			assert.ErrorContains(t, plan.Blocked, "sub/inner")
			assert.Equal(t, []string{"sub"}, plan.Changed)

			inspection, err := r.commands().InspectSubmoduleUpdate(config, SubmoduleInHead)
			branchPushRequireNoError(t, err)
			assert.ErrorContains(t, inspection.Replaced, "sub/inner")
		})
	}
}

// With submodule.recurse, a plain reset would discard the submodule's changes.
func TestSubmoduleNukeWithRecurse(t *testing.T) {
	r := newSubmoduleSyncRepos(t)
	gitTest(t, r.root, "config", "submodule.recurse", "true")
	gitTest(t, r.sub, "checkout", "-q", "--detach")
	staged := branchPlacementTestCommit(t, r.sub, "file", "staged\n", "staged")
	gitTest(t, r.root, "add", "sub")
	writeTestFile(t, filepath.Join(r.sub, "file"), []byte("dirty\n"), 0o644)

	plan := r.inspectNuke()
	assert.Equal(t, []string{"sub"}, plan.Stash)
	assert.Equal(t, []SubmoduleLeftBehind{{Path: "sub", Count: 1}}, plan.LeftBehind)
	commands := r.commands()
	t.Chdir(r.root)
	branchPushRequireNoError(t, commands.Stash(&models.SubmoduleConfig{Path: "sub"}))
	workingTree := &WorkingTreeCommands{GitCommon: commands.GitCommon}
	branchPushRequireNoError(t, workingTree.ResetHardToHead(plan.HasSubmodules))
	// The reset left the submodule alone; the update moves it.
	assert.Equal(t, staged, gitTest(t, r.sub, "rev-parse", "HEAD"))
	branchPushRequireNoError(t, commands.UpdateToRecorded(&models.SubmoduleConfig{Name: "sub", Path: "sub"}, false, nil))

	assert.Equal(t, r.base, gitTest(t, r.sub, "rev-parse", "HEAD"))
	assert.Empty(t, gitTest(t, r.root, "status", "--porcelain"))
	assert.Equal(t, "dirty", gitTest(t, r.sub, "show", "stash@{0}:file"))
}

// Runs what "Nuke working tree" runs, over nested submodules: afterwards all
// are clean and in step, and the plan warned of every commit left on no branch.
func TestSubmoduleNukeSequenceNested(t *testing.T) {
	commitDetached := func(t *testing.T, dir, message string) {
		t.Helper()
		gitTest(t, dir, "checkout", "-q", "--detach")
		gitTest(t, dir, "commit", "-q", "--allow-empty", "-m", message)
	}
	for name, setup := range map[string]func(t *testing.T, r submoduleSyncRepos, inner string){
		"staged commit only": func(t *testing.T, r submoduleSyncRepos, inner string) {
			t.Helper()
			commitDetached(t, inner, "local")
			gitTest(t, r.sub, "add", "inner")
		},
		"staged commit and changes at both levels": func(t *testing.T, r submoduleSyncRepos, inner string) {
			t.Helper()
			commitDetached(t, inner, "local")
			gitTest(t, r.sub, "add", "inner")
			writeTestFile(t, filepath.Join(inner, "file"), []byte("dirty\n"), 0o644)
			writeTestFile(t, filepath.Join(r.sub, "file"), []byte("dirty\n"), 0o644)
		},
		"staged commit in a submodule that moves": func(t *testing.T, r submoduleSyncRepos, inner string) {
			t.Helper()
			commitDetached(t, r.sub, "local above")
			commitDetached(t, inner, "local")
			gitTest(t, r.sub, "add", "inner")
			gitTest(t, r.root, "add", "sub")
		},
		"commits recorded below a commit that is left": func(t *testing.T, r submoduleSyncRepos, inner string) {
			t.Helper()
			commitDetached(t, inner, "local")
			gitTest(t, r.sub, "checkout", "-q", "--detach")
			gitTest(t, r.sub, "commit", "-qam", "record local")
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newSubmoduleSyncRepos(t)
			inner, _ := r.addNested()
			setup(t, r, inner)
			heads := map[string]string{}
			for _, dir := range []string{"sub", "sub/inner"} {
				heads[dir] = gitTest(t, filepath.Join(r.root, dir), "rev-parse", "HEAD")
			}

			plan := r.inspectNuke()
			commands := r.commands()
			t.Chdir(r.root)
			branchPushRequireNoError(t, commands.UnstageSubmoduleCommits(plan.Unstage))
			for _, p := range plan.Stash {
				branchPushRequireNoError(t, commands.Stash(&models.SubmoduleConfig{Path: p}))
			}
			workingTree := &WorkingTreeCommands{GitCommon: commands.GitCommon}
			branchPushRequireNoError(t, workingTree.ResetHardToHead(plan.HasSubmodules))
			branchPushRequireNoError(t, workingTree.RemoveUntrackedFiles())
			for _, p := range plan.Restored {
				branchPushRequireNoError(t, commands.UpdateToRecorded(&models.SubmoduleConfig{Path: p}, false, nil))
			}

			var abandoned []string
			for dir, before := range heads {
				full := filepath.Join(r.root, dir)
				assert.Empty(t, gitTest(t, full, "status", "--porcelain", "--ignore-submodules=none"), dir)
				onBranch := gitTest(t, full, "branch", "--all", "--format=%(refname)", "--contains", before)
				if !strings.Contains(onBranch, "refs/") && gitTest(t, full, "rev-parse", "HEAD") != before {
					abandoned = append(abandoned, dir)
				}
			}
			assert.Empty(t, gitTest(t, r.root, "status", "--porcelain", "--ignore-submodules=none"))
			warned := make([]string, 0, len(plan.LeftBehind))
			for _, left := range plan.LeftBehind {
				warned = append(warned, left.Path)
			}
			assert.ElementsMatch(t, abandoned, warned)
		})
	}
}

package controllers

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
	"github.com/stretchr/testify/assert"
)

// Reset flows from the branch pane and the s h, s m, s s keys. The prompts are
// compared in full, marks left out.

// resetWordingStart starts a reset of the current branch to the branch label, as s h,
// s m and s s do, and runs its inspection.
func resetWordingStart(t *testing.T, f *branchSyncPushFixture, ui *branchSyncCurrentPullUI, mode, label string) {
	t.Helper()
	if err := helpers.ResetCurrentToCapturedSourceMode(f.sync.c.HelperCommon, label, "refs/heads/"+label, mode); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if mode == "hard" {
		// A hard reset first inspects its files at risk on a worker, then asks.
		if err := ui.runWorker(t); err != nil {
			t.Fatal(err)
		}
		if err := ui.runUI(t); err != nil {
			t.Fatal(err)
		}
	}
}

func resetWordingLastConfirm(t *testing.T, ui *branchSyncCurrentPullUI) types.ConfirmOpts {
	t.Helper()
	if len(ui.confirms) == 0 {
		t.Fatal("no confirmation was asked")
	}
	return ui.confirms[len(ui.confirms)-1]
}

func resetWordingShort(oid string) string { return utils.ShortHash(oid) }

func TestBranchActionResetWordingQuestionsAndEffects(t *testing.T) {
	t.Run("hard with tracked changes that lose commits", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		base := branchSyncPushGit(t, f.root, "rev-parse", "main")
		branchSyncPushGit(t, f.root, "checkout", "-q", "topic")
		if err := os.WriteFile(filepath.Join(f.root, "tracked"), []byte("work"), 0o600); err != nil {
			t.Fatal(err)
		}
		resetWordingStart(t, f, ui, "hard", "main")
		confirm := resetWordingLastConfirm(t, ui)
		assert.Equal(t, "Hard reset", confirm.Title)
		assert.Equal(t, fmt.Sprintf("Reset topic to main, %s \"base\"?\n\n"+
			"topic is currently at %s \"topic\". 1 of its commits would become unreachable from any branch.\n\n"+
			"The index and working tree will be reset. All uncommitted changes to tracked files will be lost.",
			resetWordingShort(base), resetWordingShort(f.sourceOID)), promptmark.Strip(confirm.Prompt))
		assert.NoError(t, confirm.HandleConfirm())
		assert.NoError(t, ui.runBlockingWorker(t))
		assert.Equal(t, base, branchSyncPushGit(t, f.root, "rev-parse", "HEAD"))
		assert.Equal(t, "base", string(mustReadTracked(t, f.root)))
	})

	t.Run("hard on a clean tree", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		base := branchSyncPushGit(t, f.root, "rev-parse", "main")
		resetWordingStart(t, f, ui, "hard", "topic")
		confirm := resetWordingLastConfirm(t, ui)
		assert.Equal(t, "Hard reset", confirm.Title)
		assert.Equal(t, fmt.Sprintf("Reset main to topic, %s \"topic\"?\n\n"+
			"main is currently at %s \"base\".\n\n"+
			"The index and working tree will be reset.", resetWordingShort(f.sourceOID), resetWordingShort(base)), promptmark.Strip(confirm.Prompt))
	})

	t.Run("mixed and soft say what they do with the index and working tree", func(t *testing.T) {
		for _, tc := range []struct{ mode, title, effect string }{
			{"mixed", "Mixed reset", "The index will be reset. The working tree will not."},
			{"soft", "Soft reset", "The index and working tree will not be reset."},
		} {
			t.Run(tc.mode, func(t *testing.T) {
				f, ui, _ := branchActionResetFixture(t)
				base := branchSyncPushGit(t, f.root, "rev-parse", "main")
				resetWordingStart(t, f, ui, tc.mode, "topic")
				confirm := resetWordingLastConfirm(t, ui)
				assert.Equal(t, tc.title, confirm.Title)
				assert.Equal(t, fmt.Sprintf("Reset main to topic, %s \"topic\"?\n\n"+
					"main is currently at %s \"base\".\n\n%s", resetWordingShort(f.sourceOID), resetWordingShort(base), tc.effect),
					promptmark.Strip(confirm.Prompt))
				assert.NoError(t, confirm.HandleConfirm())
				assert.NoError(t, ui.runBlockingWorker(t))
				assert.Equal(t, f.sourceOID, branchSyncPushGit(t, f.root, "rev-parse", "HEAD"))
			})
		}
	})

	t.Run("detached HEAD moves", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		base := branchSyncPushGit(t, f.root, "rev-parse", "main")
		branchSyncPushGit(t, f.root, "checkout", "-q", "--detach", f.sourceOID)
		resetWordingStart(t, f, ui, "soft", "main")
		confirm := resetWordingLastConfirm(t, ui)
		assert.Equal(t, fmt.Sprintf("Move HEAD to main, %s \"base\"?\n\n"+
			"HEAD is currently at %s \"topic\".\n\n"+
			"The index and working tree will not be reset.", resetWordingShort(base), resetWordingShort(f.sourceOID)),
			promptmark.Strip(confirm.Prompt))
	})

	t.Run("detached HEAD counts the commits that nothing keeps", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		base := branchSyncPushGit(t, f.root, "rev-parse", "main")
		branchSyncPushGit(t, f.root, "checkout", "-q", "--detach", f.sourceOID)
		branchSyncPushGit(t, f.root, "branch", "-q", "-D", "topic")
		resetWordingStart(t, f, ui, "mixed", "main")
		confirm := resetWordingLastConfirm(t, ui)
		assert.Equal(t, fmt.Sprintf("Move HEAD to main, %s \"base\"?\n\n"+
			"HEAD is currently at %s \"topic\". 1 commit would become unreachable from any branch.\n\n"+
			"The index will be reset. The working tree will not.", resetWordingShort(base), resetWordingShort(f.sourceOID)),
			promptmark.Strip(confirm.Prompt))
	})
}

func TestBranchActionResetWordingSameCommit(t *testing.T) {
	t.Run("hard with tracked changes discards them", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		if err := os.WriteFile(filepath.Join(f.root, "tracked"), []byte("work"), 0o600); err != nil {
			t.Fatal(err)
		}
		resetWordingStart(t, f, ui, "hard", "main")
		confirm := resetWordingLastConfirm(t, ui)
		assert.Equal(t, "Hard reset", confirm.Title)
		assert.Equal(t, "Discard all uncommitted changes to tracked files?", promptmark.Strip(confirm.Prompt))
	})

	t.Run("hard without changes says there is nothing to reset", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		resetWordingStart(t, f, ui, "hard", "main")
		assertResetNothingToReset(t, f, ui)
	})

	t.Run("mixed with staged changes unstages them", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		if err := os.WriteFile(filepath.Join(f.root, "tracked"), []byte("staged"), 0o600); err != nil {
			t.Fatal(err)
		}
		branchSyncPushGit(t, f.root, "add", "tracked")
		resetWordingStart(t, f, ui, "mixed", "main")
		confirm := resetWordingLastConfirm(t, ui)
		assert.Equal(t, "Mixed reset", confirm.Title)
		assert.Equal(t, "Unstage all changes?", promptmark.Strip(confirm.Prompt))
	})

	t.Run("mixed with only unstaged changes says there is nothing to reset", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		if err := os.WriteFile(filepath.Join(f.root, "tracked"), []byte("unstaged"), 0o600); err != nil {
			t.Fatal(err)
		}
		resetWordingStart(t, f, ui, "mixed", "main")
		assertResetNothingToReset(t, f, ui)
	})

	t.Run("soft says there is nothing to reset", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		if err := os.WriteFile(filepath.Join(f.root, "tracked"), []byte("unstaged"), 0o600); err != nil {
			t.Fatal(err)
		}
		resetWordingStart(t, f, ui, "soft", "main")
		assertResetNothingToReset(t, f, ui)
	})
}

func assertResetNothingToReset(t *testing.T, f *branchSyncPushFixture, ui *branchSyncCurrentPullUI) {
	t.Helper()
	wrapper := f.sync.c.HelperCommon.IGuiCommon.(*branchActionResetUI)
	assert.Equal(t, []string{"There is nothing to reset."}, wrapper.toasts)
	assert.Empty(t, ui.confirms, "nothing to reset asks nothing")
	assert.Empty(t, ui.blockingWorkers, "nothing to reset runs nothing")
}

func TestBranchActionResetWordingChangedWhileAsked(t *testing.T) {
	f, ui, _ := branchActionResetFixture(t)
	base := branchSyncPushGit(t, f.root, "rev-parse", "main")
	resetWordingStart(t, f, ui, "hard", "topic")
	asked := resetWordingLastConfirm(t, ui)
	assert.Equal(t, fmt.Sprintf("Reset main to topic, %s \"topic\"?\n\n"+
		"main is currently at %s \"base\".\n\n"+
		"The index and working tree will be reset.", resetWordingShort(f.sourceOID), resetWordingShort(base)), promptmark.Strip(asked.Prompt))

	// New uncommitted changes to a tracked file appear after the question.
	if err := os.WriteFile(filepath.Join(f.root, "tracked"), []byte("new work"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := asked.HandleConfirm(); err != nil {
		t.Fatal(err)
	}
	if err := ui.runBlockingWorker(t); err != nil {
		t.Fatal(err)
	}
	// The changed facts are shown again: the fresh review is inspected on a worker first.
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	fresh := resetWordingLastConfirm(t, ui)
	assert.Equal(t, "Hard reset", fresh.Title)
	assert.Equal(t, fmt.Sprintf("The repository has changed since you were asked.\n\n"+
		"Reset main to topic, %s \"topic\"?\n\n"+
		"main is currently at %s \"base\".\n\n"+
		"The index and working tree will be reset. All uncommitted changes to tracked files will be lost.",
		resetWordingShort(f.sourceOID), resetWordingShort(base)), promptmark.Strip(fresh.Prompt))
	assert.Equal(t, base, branchSyncPushGit(t, f.root, "rev-parse", "HEAD"), "nothing ran after the change")
	assert.Equal(t, "new work", string(mustReadTracked(t, f.root)))
}

func TestBranchActionResetWordingSoftDuringAMerge(t *testing.T) {
	t.Run("asked when a merge is already in progress, Git's refusal is shown without a question", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		// main and topic change the tracked file differently, so this merge conflicts.
		resetWordingDivergeForMerge(t, f.root)
		resetWordingStartMerge(t, f.root)
		if err := helpers.ResetCurrentToCapturedSourceMode(f.sync.c.HelperCommon, "topic", "refs/heads/topic", "soft"); err != nil {
			t.Fatal(err)
		}
		// The facts are read on the worker, and the refusal is shown instead of the question.
		if err := ui.runWorker(t); err != nil {
			t.Fatal(err)
		}
		err := ui.runUI(t)
		if assert.Error(t, err) {
			assert.Equal(t, "Can't do a soft reset during a merge. Finish or abort it first.", err.Error())
		}
		assert.Empty(t, ui.confirms)
	})

	t.Run("a merge that starts after the question is refused by Git when the reset runs", func(t *testing.T) {
		f, ui, _ := branchActionResetFixture(t)
		resetWordingDivergeForMerge(t, f.root)
		resetWordingStart(t, f, ui, "soft", "topic")
		confirm := resetWordingLastConfirm(t, ui)
		resetWordingStartMerge(t, f.root)
		if err := confirm.HandleConfirm(); err != nil {
			t.Fatal(err)
		}
		err := ui.runBlockingWorker(t)
		assert.Equal(t, "Can't do a soft reset during a merge. Finish or abort it first.", err.Error())
		assert.Equal(t, "main", branchSyncPushGit(t, f.root, "rev-parse", "--abbrev-ref", "HEAD"))
		assert.Empty(t, ui.blockingWorkers, "the refused reset ran nothing")
	})

	t.Run("the disabled reason of s s comes from the model", func(t *testing.T) {
		f, _, _ := branchActionResetFixture(t)
		f.ui.model.WorkingTreeStateAtLastCommitRefresh = models.WorkingTreeState{Merging: true}
		reason := resetSoftRefusal(f.sync.c)
		if assert.NotNil(t, reason) {
			assert.Equal(t, "Can't do a soft reset during a merge. Finish or abort it first.", reason.Text)
		}
		f.ui.model.WorkingTreeStateAtLastCommitRefresh = models.WorkingTreeState{}
		assert.Nil(t, resetSoftRefusal(f.sync.c))
	})
}

// resetWordingDivergeForMerge makes a branch clean that main can merge without conflicts,
// and gives main a commit of its own, so that the merge is not a fast-forward.
func resetWordingDivergeForMerge(t *testing.T, root string) {
	t.Helper()
	branchSyncPushGit(t, root, "checkout", "-qb", "clean", "main~0")
	if err := os.WriteFile(filepath.Join(root, "clean"), []byte("clean\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	branchSyncPushGit(t, root, "add", "clean")
	branchSyncPushGit(t, root, "commit", "-qm", "clean")
	branchSyncPushGit(t, root, "checkout", "-q", "main")
	if err := os.WriteFile(filepath.Join(root, "mainfile"), []byte("main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	branchSyncPushGit(t, root, "add", "mainfile")
	branchSyncPushGit(t, root, "commit", "-qm", "main side")
}

// resetWordingStartMerge starts the merge of clean into main, which stops before the commit.
func resetWordingStartMerge(t *testing.T, root string) {
	t.Helper()
	branchSyncPushGit(t, root, "merge", "--no-commit", "-q", "clean")
	if _, err := os.Stat(filepath.Join(root, ".git", "MERGE_HEAD")); err != nil {
		t.Fatal("merge did not start")
	}
}

func mustReadTracked(t *testing.T, root string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "tracked"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

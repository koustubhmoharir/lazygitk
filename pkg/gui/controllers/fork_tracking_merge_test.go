package controllers

import (
	"errors"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/git_commands"
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gocui"
	guicontext "github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/types"

	"github.com/jesseduffield/lazygit/pkg/gui/controllers/helpers"
)

func TestForkTrackingMergeBehindShowsCountsAndDefaultsFastForward(t *testing.T) {
	f, ui := branchActionMergeFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/main", f.sourceOID)
	branchSyncPushGit(t, f.root, "config", "branch.main.remote", "origin")
	branchSyncPushGit(t, f.root, "config", "branch.main.merge", "refs/heads/main")
	if err := helpers.MergeFetchedTracking(f.sync.c.HelperCommon, "refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	menu := f.ui.menus[len(f.ui.menus)-1]
	if menu.InitialIndex != 1 || !strings.Contains(menu.Prompt, "Ahead: 0  Behind: 1") || !strings.Contains(menu.Prompt, f.sourceOID[:8]) {
		t.Fatalf("incorrect review: %+v", menu)
	}
	if menu.Items[1].DisabledReason != nil {
		t.Fatalf("fast-forward disabled: %+v", menu.Items[1].DisabledReason)
	}
}

func TestForkTrackingMergeDivergedDisablesFastForward(t *testing.T) {
	f, ui := branchActionMergeFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/main", f.sourceOID)
	branchSyncPushGit(t, f.root, "commit", "--allow-empty", "-qm", "local")
	if err := helpers.MergeFetchedTracking(f.sync.c.HelperCommon, "refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	menu := f.ui.menus[len(f.ui.menus)-1]
	if menu.InitialIndex != 0 || !strings.Contains(menu.Prompt, "Ahead: 1  Behind: 1") || menu.Items[1].DisabledReason == nil {
		t.Fatalf("incorrect divergent review: %+v", menu)
	}
}

func TestForkTrackingMergeSelectsUpstreamFirst(t *testing.T) {
	f, ui := branchActionMergeFixture(t)
	branchSyncPushGit(t, f.root, "remote", "add", "fork", f.remote)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/main", f.sourceOID)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/fork/main", f.sourceOID)
	branchSyncPushGit(t, f.root, "config", "branch.main.remote", "fork")
	branchSyncPushGit(t, f.root, "config", "branch.main.merge", "refs/heads/main")
	if err := helpers.MergeFetchedTracking(f.sync.c.HelperCommon, "refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	menu := f.ui.menus[len(f.ui.menus)-1]
	if len(menu.Items) != 2 || !strings.Contains(menu.Items[0].Label, "fork/main") || !strings.Contains(menu.Items[0].Label, "(tracking branch)") {
		t.Fatalf("incorrect choices: %+v", menu.Items)
	}
}

func TestForkTrackingMergeRejectsMovedTrackingRef(t *testing.T) {
	f, ui := branchActionMergeFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/main", f.sourceOID)
	if err := helpers.MergeFetchedTracking(f.sync.c.HelperCommon, "refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	menu := f.ui.menus[len(f.ui.menus)-1]
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/main", branchSyncPushGit(t, f.root, "rev-parse", "HEAD"))
	if err := menu.Items[1].OnPress(); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); !errors.Is(err, git_commands.ErrBranchActionChanged) {
		t.Fatalf("moved tracking ref: got %v", err)
	}
}

func TestForkTrackingMergeDivergedRegularOverridesFastForwardOnlyConfig(t *testing.T) {
	f, ui := branchActionMergeFixture(t)
	branchSyncPushGit(t, f.root, "update-ref", "refs/remotes/origin/main", f.sourceOID)
	branchSyncPushGit(t, f.root, "commit", "--allow-empty", "-qm", "local")
	branchSyncPushGit(t, f.root, "config", "merge.ff", "only")
	if err := helpers.MergeFetchedTracking(f.sync.c.HelperCommon, "refs/heads/main"); err != nil {
		t.Fatal(err)
	}
	if err := ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	menu := f.ui.menus[len(f.ui.menus)-1]
	branchActionMergeChoose(t, ui, menu, "branch.merge.regular")
	if err := ui.runBlockingWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runBlockingWorker(t); err != nil {
		t.Fatal(err)
	}
	if err := ui.runUI(t); err != nil {
		t.Fatal(err)
	}
	if parents := strings.Fields(branchSyncPushGit(t, f.root, "show", "-s", "--format=%P", "HEAD")); len(parents) != 2 {
		t.Fatalf("merge parents: %v", parents)
	}
}

func TestForkTrackingCommitBindingRequiresOneBranchTip(t *testing.T) {
	tip := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	plain := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	branches := []*models.Branch{{Name: "main", Head: true, CommitHash: tip}}
	sync := branchSyncBindingFixture(branchSyncBindingContext(guicontext.LOCAL_COMMITS_CONTEXT_KEY), branches, nil)
	commits := []*models.Commit{historicalTestCommit(tip), historicalTestCommit(plain)}
	setBranchSyncCommits(sync, commits, 0, 0)
	controller := NewLocalCommitsController(sync.c, nil)
	opts := types.KeybindingsOpts{GetKeys: func(config.Keybinding) []gocui.Key { return nil }}
	binding := controller.mergeCommitTipBinding(opts)
	if binding.GetDescription() != mergeTrackingLabel {
		t.Fatalf("current tip action: %q", binding.GetDescription())
	}
	if reason := binding.GetDisabledReason(); reason != nil {
		t.Fatalf("branch tip disabled: %+v", reason)
	}
	setBranchSyncCommits(sync, commits, 1, 1)
	// Recreate the trait because it captures the context at construction.
	controller = NewLocalCommitsController(sync.c, nil)
	reason := controller.mergeCommitTipBinding(opts).GetDisabledReason()
	if reason == nil || !reason.Inapplicable {
		t.Fatalf("non-tip reason: %+v", reason)
	}
	setBranchSyncCommits(sync, commits, 0, 1)
	controller = NewLocalCommitsController(sync.c, nil)
	if reason := controller.mergeCommitTipBinding(opts).GetDisabledReason(); reason == nil {
		t.Fatal("range enabled")
	}
}

func TestMergeCommitTipFastForwardBindingRequiresOneTip(t *testing.T) {
	tip := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	plain := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	sync := branchSyncBindingFixture(branchSyncBindingContext(guicontext.LOCAL_COMMITS_CONTEXT_KEY), []*models.Branch{{Name: "main", CommitHash: tip}}, nil)
	commits := []*models.Commit{historicalTestCommit(tip), historicalTestCommit(plain)}
	opts := types.KeybindingsOpts{GetKeys: func(config.Keybinding) []gocui.Key { return nil }}
	for _, tc := range []struct {
		start, end int
		disabled   bool
	}{{0, 0, false}, {1, 1, true}, {0, 1, true}} {
		setBranchSyncCommits(sync, commits, tc.start, tc.end)
		binding := NewLocalCommitsController(sync.c, nil).fastForwardCommitTipBinding(opts)
		if got := binding.GetDisabledReason() != nil; got != tc.disabled {
			t.Fatalf("selection %d..%d: disabled = %v", tc.start, tc.end, got)
		}
	}
}

func TestFastForwardNonTipReasonIsNotInapplicable(t *testing.T) {
	tip := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	plain := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	sync := branchSyncBindingFixture(branchSyncBindingContext(guicontext.LOCAL_COMMITS_CONTEXT_KEY), []*models.Branch{{Name: "main", CommitHash: tip}}, nil)
	commits := []*models.Commit{historicalTestCommit(tip), historicalTestCommit(plain)}
	setBranchSyncCommits(sync, commits, 1, 1)
	opts := types.KeybindingsOpts{GetKeys: func(config.Keybinding) []gocui.Key { return nil }}
	controller := NewLocalCommitsController(sync.c, nil)

	ff := controller.fastForwardCommitTipBinding(opts).GetDisabledReason()
	if ff == nil || ff.Inapplicable || ff.Text != "The selected commit is not the tip of a local branch." {
		t.Fatalf("fast-forward reason: %+v", ff)
	}
	merge := controller.mergeCommitTipBinding(opts).GetDisabledReason()
	if merge == nil || !merge.Inapplicable {
		t.Fatalf("merge reason: %+v", merge)
	}
}

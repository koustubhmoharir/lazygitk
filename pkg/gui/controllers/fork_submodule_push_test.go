package controllers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

// submodulePushFixture adds to the push fixture a checked-out main that records
// an unpushed commit of the submodule "sub".
type submodulePushFixture struct {
	*branchSyncPushFixture
	sub, subRemote, subTip string
}

func newSubmodulePushFixture(t *testing.T) *submodulePushFixture {
	t.Helper()
	f := &submodulePushFixture{branchSyncPushFixture: newBranchSyncPushFixture(t)}
	dir := t.TempDir()
	seed := filepath.Join(dir, "seed")
	f.subRemote = filepath.Join(dir, "sub.git")
	f.sub = filepath.Join(f.root, "sub")
	branchSyncPushGit(t, dir, "init", "--bare", "-q", "-b", "main", f.subRemote)
	branchSyncPushGit(t, dir, "init", "-q", "-b", "main", seed)
	submoduleCommit := func(repo, message string) {
		branchSyncPushGit(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", message)
	}
	submoduleCommit(seed, "sub base")
	branchSyncPushGit(t, seed, "push", "-q", f.subRemote, "main")
	branchSyncPushGit(t, f.root, "-c", "protocol.file.allow=always", "submodule", "add", "-q", f.subRemote, "sub")
	submoduleCommit(f.sub, "sub change")
	f.subTip = branchSyncPushGit(t, f.sub, "rev-parse", "HEAD")
	branchSyncPushGit(t, f.root, "add", "sub")
	branchSyncPushGit(t, f.root, "commit", "-qm", "add submodule")
	f.sourceOID = branchSyncPushGit(t, f.root, "rev-parse", "HEAD")
	f.ui.model.Submodules = []*models.SubmoduleConfig{{Name: "sub", Path: "sub"}}
	return f
}

// choosePush chooses an item of the push menu and returns the submodule menu.
func (f *submodulePushFixture) choosePush(t *testing.T, id string) types.CreateMenuOptions {
	t.Helper()
	f.open(t, branchSyncSource{name: "main"})
	if err := menuItem(t, f.ui.menus[0], id).OnPress(); err != nil {
		t.Fatal(err)
	}
	f.ui.runPending(t)
	menu := f.ui.menus[len(f.ui.menus)-1]
	if menu.Title != "Submodule commits not pushed" {
		t.Fatalf("expected the submodule menu, got %q", menu.Title)
	}
	return menu
}

func (f *submodulePushFixture) assertParentNotPushed(t *testing.T) {
	t.Helper()
	if got := branchSyncPushGit(t, f.remote, "for-each-ref", "refs/heads"); got != "" {
		t.Fatalf("parent was pushed: %s", got)
	}
}

func menuCommandIDs(menu types.CreateMenuOptions) string {
	ids := make([]string, len(menu.Items))
	for i, item := range menu.Items {
		ids[i] = item.CommandID
	}
	return strings.Join(ids, " ")
}

const submodulePushMenuIDs = "branch.push-selected.submodules-push branch.push-selected.submodules-enter-0 branch.push-selected.submodules-fetch"

func TestSubmodulePushMenuOnEveryRoute(t *testing.T) {
	for _, id := range []string{"branch.push-selected.execute", "branch.push-selected.force-with-lease"} {
		t.Run(id, func(t *testing.T) {
			f := newSubmodulePushFixture(t)
			menu := f.choosePush(t, id)
			// Exactly these: nothing pushes only the parent. The UI adds Cancel.
			if got := menuCommandIDs(menu); got != submodulePushMenuIDs || menu.HideCancel {
				t.Fatalf("menu items = %s", got)
			}
			if menu.InitialIndex != 0 || menu.Items[0].DisabledReason != nil || promptmark.Strip(menu.Items[0].Label) != "Push submodules, then main" || promptmark.Strip(menu.Items[1].Label) != "Enter sub" {
				t.Fatalf("unexpected default or labels: %+v", menu.Items)
			}
			prompt := promptmark.Strip(menu.Prompt)
			if !strings.Contains(prompt, "main needs submodule commits that are on no remote") || !strings.Contains(prompt, "\nsub: 1 commit on main to origin/main") {
				t.Fatalf("prompt = %q", prompt)
			}
			f.assertParentNotPushed(t)
			if len(f.ui.confirms) != 0 || len(f.ui.workers) != 0 {
				t.Fatal("the push went on behind the menu")
			}
		})
	}
}

func TestSubmodulePushMenuBlockedAndCancel(t *testing.T) {
	f := newSubmodulePushFixture(t)
	branchSyncPushGit(t, f.sub, "checkout", "-q", "--detach")
	branchSyncPushGit(t, f.sub, "branch", "-f", "main", "origin/main")
	f.ui.model.Submodules = nil
	menu := f.choosePush(t, "branch.push-selected.execute")
	reason := menu.Items[0].DisabledReason
	if reason == nil || reason.Text != "sub: no branch to push; enter it and check out or create a branch with the commits" || menu.InitialIndex != 1 {
		t.Fatalf("blocked push: reason %+v, default %d", reason, menu.InitialIndex)
	}
	// Without a submodule config there is nothing to enter.
	if got := menuCommandIDs(menu); got != "branch.push-selected.submodules-push branch.push-selected.submodules-fetch" {
		t.Fatalf("menu items = %s", got)
	}
	if err := menu.OnCancel(); err != nil {
		t.Fatal(err)
	}
	f.ui.runPending(t)
	if got := f.ui.menus[len(f.ui.menus)-1].Title; got != f.sync.c.Tr.BranchSyncPushMenu {
		t.Fatalf("cancel opened %q", got)
	}
}

func TestSubmodulePushThenParent(t *testing.T) {
	f := newSubmodulePushFixture(t)
	menu := f.choosePush(t, "branch.push-selected.execute")
	if err := menu.Items[0].OnPress(); err != nil {
		t.Fatal(err)
	}
	f.ui.runPending(t) // push the submodule
	if len(f.ui.state.operations) != 0 {
		t.Fatal("the branch is still marked busy when the parent push starts")
	}
	f.ui.runPending(t) // inspect again and prepare
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if got := branchSyncPushGit(t, f.subRemote, "rev-parse", "main"); got != f.subTip {
		t.Fatalf("submodule remote got %s", got)
	}
	if got := branchSyncPushGit(t, f.remote, "rev-parse", "main"); got != f.sourceOID {
		t.Fatalf("parent remote got %s", got)
	}
}

func TestSubmodulePushFailureLeavesParent(t *testing.T) {
	f := newSubmodulePushFixture(t)
	hook := filepath.Join(f.subRemote, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	menu := f.choosePush(t, "branch.push-selected.execute")
	if err := menu.Items[0].OnPress(); err != nil {
		t.Fatal(err)
	}
	err := f.ui.runWorker(t)
	if err == nil || !strings.HasPrefix(err.Error(), "sub: ") {
		t.Fatalf("submodule push error = %v", err)
	}
	if len(f.ui.ui) != 0 || len(f.ui.workers) != 0 || len(f.ui.state.operations) != 0 {
		t.Fatal("a failed submodule push went on")
	}
	f.assertParentNotPushed(t)
}

func TestSubmodulePushFetchAndCheckAgain(t *testing.T) {
	f := newSubmodulePushFixture(t)
	menu := f.choosePush(t, "branch.push-selected.execute")
	// Publish behind the submodule's back: only a fetch can show it.
	branchSyncPushGit(t, f.subRemote, "-c", "protocol.file.allow=always", "fetch", "-q", f.sub, "+main:main")
	if err := menuItem(t, menu, "branch.push-selected.submodules-fetch").OnPress(); err != nil {
		t.Fatal(err)
	}
	f.ui.runPending(t) // fetch
	f.ui.runPending(t) // inspect again and prepare
	if err := f.ui.runWorker(t); err != nil {
		t.Fatal(err)
	}
	if got := branchSyncPushGit(t, f.remote, "rev-parse", "main"); got != f.sourceOID {
		t.Fatalf("parent remote got %s", got)
	}
}

package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var LockUnlock = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Lock a linked worktree from its F2 menu, with and without a reason, and unlock it; a locked worktree can't be moved",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.CreateFileAndAdd("README.md", "hello world")
		shell.Commit("initial commit")
		shell.AddWorktree("mybranch", "../linked-worktree", "newbranch")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Worktrees().
			Focus().
			NavigateToLine(Contains("linked-worktree")).
			Press(keys.Universal.Edit)

		// Lock with a reason. The menu then offers to unlock it, and names the reason.
		t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree")).
			Select(Contains("Lock")).
			Tooltip(Contains("A locked worktree can't be moved or removed, and Git keeps its data when its directory is missing")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Why is it locked? (optional)")).
			Type("on a USB disk").
			Confirm()

		t.ExpectToast(Equals("Locked linked-worktree"))
		t.FileSystem().PathPresent(".git/worktrees/linked-worktree/locked")

		t.Views().Worktrees().
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree")).
			Select(Contains("Move")).
			Confirm()

		t.ExpectToast(Equals("Disabled: It is locked. Unlock it first."))

		t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree")).
			Select(Contains("Unlock (on a USB disk)")).
			Confirm()

		t.ExpectToast(Equals("Unlocked linked-worktree"))
		t.FileSystem().PathNotPresent(".git/worktrees/linked-worktree/locked")

		// Lock without a reason: the prompt is optional, and the menu offers plain Unlock.
		t.Views().Worktrees().
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree")).
			Select(Contains("Lock")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Why is it locked? (optional)")).
			Confirm()

		t.ExpectToast(Equals("Locked linked-worktree"))

		t.Views().Worktrees().
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree")).
			Select(Contains("Unlock")).
			Confirm()

		t.ExpectToast(Equals("Unlocked linked-worktree"))
	},
})

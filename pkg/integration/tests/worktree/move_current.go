package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveCurrent = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move the worktree that lazygitk is in: it ends in the same worktree at the new path, and the recent repositories list the new path instead of the old one",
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
			Press(keys.Universal.Select)

		t.ExpectToast(Equals("Opened repo"))

		// The current worktree is listed first.
		t.Views().Worktrees().
			Lines(
				Contains("linked-worktree").IsSelected(),
				Contains("(main worktree)"),
			).
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree")).
			Select(Contains("Move")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("New directory path of linked-worktree:")).
			Clear().
			Type("../moved-worktree").
			Confirm()

		// The repository is switched to the new path, and the worktrees list is still focused.
		t.ExpectToast(Equals("Opened repo"))

		t.Views().Status().
			Lines(
				Contains("repo(moved-worktree) → newbranch"),
			)

		// The current worktree is listed first.
		t.Views().Worktrees().
			Lines(
				Contains("moved-worktree").IsSelected(),
				Contains("(main worktree)"),
			).
			IsFocused()

		t.FileSystem().
			PathPresent("../moved-worktree/README.md").
			PathNotPresent("../linked-worktree")

		// Back in the main worktree, the recent repositories offer the moved one, and not the old path.
		t.Views().Worktrees().
			NavigateToLine(Contains("(main worktree)")).
			Press(keys.Universal.Select)

		t.ExpectToast(Equals("Opened repo"))

		t.GlobalPress(keys.Universal.OpenRecentRepos)

		t.ExpectPopup().Menu().
			Title(Equals("Recent repositories")).
			Lines(
				Contains("moved-worktree").IsSelected(),
				Contains("Cancel"),
			).
			Cancel()
	},
})

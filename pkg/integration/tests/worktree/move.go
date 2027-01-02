package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Move = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move a linked worktree from its F2 menu: an existing directory is refused, and a missing parent directory is created",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.CreateFileAndAdd("README.md", "hello world")
		shell.Commit("initial commit")
		shell.AddWorktree("mybranch", "../linked-worktree", "newbranch")
		shell.AddFileInWorktreeOrSubmodule("../linked-worktree", "uncommitted.txt", "not committed")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Worktrees().
			Focus().
			Lines(
				Contains("(main worktree)").IsSelected(),
				Contains("linked-worktree"),
			).
			NavigateToLine(Contains("linked-worktree")).
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree")).
			Select(Contains("Move")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("New directory path of linked-worktree:")).
			InitialText(Contains("linked-worktree")).
			Clear().
			Type("..").
			Confirm()

		t.ExpectToast(Contains("already exists."))

		// The prompt stays open with the text, and a missing parent folder is created.
		t.ExpectPopup().Prompt().
			Title(Equals("New directory path of linked-worktree:")).
			Clear().
			Type("../new-parent/moved-worktree").
			Confirm()

		t.ExpectToast(Contains("Moved to "))

		t.FileSystem().
			PathPresent("../new-parent/moved-worktree/uncommitted.txt").
			PathNotPresent("../linked-worktree")

		t.Views().Worktrees().
			Lines(
				Contains("(main worktree)"),
				Contains("moved-worktree").IsSelected(),
			)
	},
})

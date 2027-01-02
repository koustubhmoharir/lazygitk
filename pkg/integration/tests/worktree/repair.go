package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Repair = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Repair a linked worktree whose directory was moved by hand: the prompt refuses the directory of another worktree and then accepts the moved one",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.CreateFileAndAdd("README.md", "hello world")
		shell.Commit("initial commit")
		shell.AddWorktree("mybranch", "../linked-worktree", "newbranch")
		shell.AddWorktree("mybranch", "../other-worktree", "otherbranch")
		// The folder is moved by hand, before lazygitk starts, which is what Repair is for.
		shell.RunCommand([]string{"mv", "../linked-worktree", "../moved-worktree"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Worktrees().
			Focus().
			Lines(
				Contains("(main worktree)").IsSelected(),
				Contains("linked-worktree"),
				Contains("other-worktree"),
			).
			NavigateToLine(Contains("linked-worktree")).
			Press(keys.Universal.Edit)

		menu := t.ExpectPopup().Menu().
			Title(Equals("Edit linked-worktree"))

		menu.Select(Contains("Move")).Confirm()
		t.ExpectToast(Equals("Disabled: Its directory is missing. Use Repair if it was moved."))

		menu.Select(Contains("Repair")).Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Where is linked-worktree now?")).
			Clear().
			Type("../other-worktree").
			Confirm()

		t.ExpectToast(Contains("isn't the directory of linked-worktree."))

		t.ExpectPopup().Prompt().
			Title(Equals("Where is linked-worktree now?")).
			Clear().
			Type("../moved-worktree").
			Confirm()

		t.ExpectToast(Contains("linked-worktree is now at "))

		t.Views().Worktrees().
			Lines(
				Contains("(main worktree)"),
				Contains("moved-worktree").IsSelected(),
				Contains("other-worktree"),
			)
	},
})

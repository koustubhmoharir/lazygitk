package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var EditMainDisabled = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The main worktree can't be moved, locked or repaired, and its F2 menu says why",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.CreateFileAndAdd("README.md", "hello world")
		shell.Commit("initial commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Worktrees().
			Focus().
			Lines(
				Contains("(main worktree)").IsSelected(),
			).
			Press(keys.Universal.Edit)

		menu := t.ExpectPopup().Menu().
			Title(Equals("Edit repo"))

		menu.Select(Contains("Move")).Confirm()
		t.ExpectToast(Equals("Disabled: The main worktree can't be moved."))

		menu.Select(Contains("Lock")).Confirm()
		t.ExpectToast(Equals("Disabled: The main worktree can't be locked."))

		menu.Select(Contains("Repair")).Confirm()
		t.ExpectToast(Equals("Disabled: Its directory is where Git expects it."))

		menu.Cancel()
	},
})

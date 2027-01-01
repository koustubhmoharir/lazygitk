package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitFromMainView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Commit what you staged without leaving the focused main view, but not while looking at a commit's diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("file1", "one\nADDED\ntwo\nthree\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Committing acts on the working tree, so it is offered over the working tree's
		// diff and does nothing over a commit's.
		t.Views().Commits().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Files.CommitChanges).
			// Nothing happened: the commit message panel would have taken the focus.
			IsFocused()

		// The file's change is staged, so the working file is committed from its own diff
		// in the focused main view, without leaving it.
		t.Views().Files().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Content(Contains("+ ADDED")).
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			Type("staged from the diff").
			Confirm()

		// The commit took the change, so the file has nothing left to show.
		t.Views().Main().
			IsFocused().
			Content(Contains("No changed files"))

		t.Views().Commits().Lines(
			Contains("staged from the diff"),
			Contains("one"),
		)
	},
})

package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RangeSelectDiffLines = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Select a range of diff lines in the focused main view with shift, and a plain move collapses it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\ntwo\nTHREE\nFOUR\nfive\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		// A range only grows while shift is held, and a plain move collapses it again.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- three"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- three"),
				Contains("- four"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- three"),
				Contains("- four"),
				Contains("+ THREE"),
			).
			Press(keys.Universal.RangeSelectUp).
			SelectedLines(
				Contains("- three"),
				Contains("- four"),
			).
			Press(keys.Universal.NextItem).
			SelectedLines(
				Contains("+ THREE"),
			)
	},
})

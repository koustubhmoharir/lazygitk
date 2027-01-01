package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var EscapeDismissesSelection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Escape clears a selected range or change block of the focused main view first, and leaves the view only once there is none",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\nTWO\nTHREE\nfour\nfive\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		// A range that is extended with shift from the first change: escape collapses it
		// to the cursor line rather than leaving.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- two"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- two"),
				Contains("- three"),
			).
			PressEscape().
			IsFocused().
			SelectedLines(
				Contains("- three"),
			).
			// A change block selected as a whole goes the same way.
			Press(keys.Main.ToggleSelectHunk).
			SelectedLines(
				Contains("- two"),
				Contains("- three"),
				Contains("+ TWO"),
				Contains("+ THREE"),
			).
			PressEscape().
			IsFocused().
			SelectedLines(
				Contains("- three"),
			).
			// With nothing left to give up, escape leaves.
			PressEscape()

		t.Views().Files().
			IsFocused()
	},
})

package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectHunkOnFocusingMainView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Focusing the main view selects its first row, a click on a change's line number selects the change block, and a click on text selects one line",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\ntwo\nTHREE\nfour\nfive\nsix\nseven\neight\nNINE\nten\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		// No key press needed: the first row of the diff is selected just by focusing.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- three"),
			).
			// Escape leaves the view.
			Press(keys.Universal.Return)

		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			// A click on a change's line number selects the change block.
			Click(0, 9).
			SelectedLines(
				Contains("- nine"),
				Contains("+ NINE"),
			).
			// A click on the text of a line in the selected block selects that line alone.
			Click(12, 10).
			SelectedLines(
				Contains("+ NINE"),
			).
			// Select the block again with b, so the context click below shows that it
			// selects only the line it is on.
			Press(config.Keybinding{"b"}).
			SelectedLines(
				Contains("- nine"),
				Contains("+ NINE"),
			).
			// A click on a context line points at it precisely, so it selects that line.
			Click(12, 7).
			SelectedLines(
				Contains(" seven"),
			)
	},
})

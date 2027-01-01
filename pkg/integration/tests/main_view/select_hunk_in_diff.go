package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectHunkInDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Toggle a change block's selection (b) in the focused main view, and step from change to change",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\ntwo\nTHREE\nFOUR\nfive\nsix\nseven\neight\nNINE\nten\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		// The block toggle widens the selection to the whole change block around the cursor,
		// which is the built-in view's change block: the two changed lines and their
		// replacements are one block, and the isolated change further down is another.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- three"),
			).
			Press(config.Keybinding{"b"}).
			SelectedLines(
				Contains("- three"),
				Contains("- four"),
				Contains("+ THREE"),
				Contains("+ FOUR"),
			).
			// The change keys step from block to block, and the selection goes with them.
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- nine"),
				Contains("+ NINE"),
			).
			Press(config.Keybinding{"["}).
			SelectedLines(
				Contains("- three"),
				Contains("- four"),
				Contains("+ THREE"),
				Contains("+ FOUR"),
			).
			Press(config.Keybinding{"b"}).
			SelectedLines(
				Contains("- three"),
			)
	},
})

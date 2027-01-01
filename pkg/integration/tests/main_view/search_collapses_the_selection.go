package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SearchCollapsesTheSelection = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Searching the focused main view leaves a single line selected at the match, whatever was selected before",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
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

		t.Views().Main().
			IsFocused().
			// A range of the change, shift held, which the search then takes away: the match
			// is in another block entirely, so the range goes with the cursor leaving it.
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- three"),
				Contains("+ THREE"),
			).
			FilterOrSearch("NINE").
			SelectedLines(
				Contains("+ NINE"),
			).
			// And the same for a range selected while a search is on: the next match is
			// not part of it either.
			Press(keys.Universal.RangeSelectUp).
			SelectedLines(
				Contains("- nine"),
				Contains("+ NINE"),
			).
			Press(keys.Universal.NextMatch).
			SelectedLines(
				Contains("+ NINE"),
			)
	},
})

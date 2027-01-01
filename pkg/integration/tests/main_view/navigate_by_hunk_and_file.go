package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var NavigateByHunkAndFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Jump from change to change and from file to file on a commit's page, and a shift-held range is dropped by a jump",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n")
		shell.CreateFileAndAdd("file2", "one\ntwo\nthree\n")
		shell.Commit("one")

		shell.UpdateFileAndAdd("file1", "one\ntwo\nTHREE\nfour\nfive\nsix\nseven\neight\nNINE\nten\n")
		shell.UpdateFileAndAdd("file2", "one\ntwo\nTHREE\n")
		shell.Commit("two")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("two").IsSelected(),
				Contains("one"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("commit"),
			).
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- three"),
			).
			// Hunk navigation moves between change blocks. A hunk, in lazygit's sense,
			// is a run of changes bounded by context; one @@ hunk may hold several.
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- nine"),
			).
			Press(config.Keybinding{"["}).
			SelectedLines(
				Contains("- three"),
			).
			// File navigation lands on the heading of the next file's diff on the commit
			// page.
			Press(config.Keybinding{"}"}).
			SelectedLines(
				Contains("M file2 ───"),
			).
			Press(config.Keybinding{"}"}).
			SelectedLines(
				Contains("M file2 ───"),
			).
			Press(config.Keybinding{"{"}).
			SelectedLines(
				Contains("M file1 ───"),
			).
			// A range that only grows while shift is held is a plain selection again once
			// we jump elsewhere, rather than stretching to wherever we land.
			Press(config.Keybinding{"]"}).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- three"),
				Contains("+ THREE"),
			).
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- nine"),
			)
	},
})

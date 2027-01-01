package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DragSelectsDiffLineRange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Dragging the mouse over the lines of the focused main view selects the range from where the mouse went down",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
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

		// The mouse-down selects the line it is on, and the drag anchors the range there,
		// one line at a time.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- three"),
			).
			ClickAndHold(12, 3).
			MouseMove(12, 4).
			SelectedLines(
				Contains("- four"),
				Contains("+ THREE"),
			).
			MouseMove(12, 5).
			SelectedLines(
				Contains("- four"),
				Contains("+ THREE"),
				Contains("+ FOUR"),
			).
			MouseRelease().
			SelectedLines(
				Contains("- four"),
				Contains("+ THREE"),
				Contains("+ FOUR"),
			)
	},
})

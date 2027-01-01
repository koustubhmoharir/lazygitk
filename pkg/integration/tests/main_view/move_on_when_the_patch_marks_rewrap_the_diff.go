package main_view

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveOnWhenThePatchMarksRewrapTheDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Taking a line into a custom patch moves the selection on to the next change, although the patch preview beside the diff narrows the diff and wraps a line above the selection",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
		config.GetUserConfig().Gui.MainPanelSplitMode = "horizontal"
		// Side by side, the patch preview takes half the width of the diff, so the long line above the change wraps.
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", strings.Repeat("a", 100)+"\none\ntwo\nthree\nfour\nfive\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("file", strings.Repeat("a", 100)+"\none\nTWO\nthree\nFOUR\nfive\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+ TWO")).
			PressTogglePatchLines().
			MarkedLines(
				Contains("+ TWO"),
			).
			SelectedLines(
				Contains("- four"),
			)
	},
})

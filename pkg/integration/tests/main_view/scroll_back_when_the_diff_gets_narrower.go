package main_view

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ScrollBackWhenTheDiffGetsNarrower = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A diff scrolled sideways scrolls back when it is rendered again narrower than where it was scrolled to",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.WrapLinesInDiffView = false
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "ONE\ntwo\nthree\nfour\nfive "+strings.Repeat("word ", 60)+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- five"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- five"),
				Contains("+ five word"),
			).
			// Alt+Right scrolls a third of the pane's width, where L scrolls a column.
			Press(config.Keybinding{"<a-right>"}).
			Press(config.Keybinding{"<a-right>"}).
			OriginX(52).
			// What is left of the diff fits in the pane, so the pane goes back to the left
			// edge. The long line is taken out of the file in the shell, and the diff is
			// rendered again.
			Tap(func() {
				t.Shell().UpdateFile("file1", "ONE\ntwo\nthree\nfour\nfive\n")
				t.GlobalPress(config.Keybinding{"<f5>"})
			}).
			OriginX(0)
	},
})

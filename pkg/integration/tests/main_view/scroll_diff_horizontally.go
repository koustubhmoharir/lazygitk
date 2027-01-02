package main_view

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ScrollDiffHorizontally = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With wrapping turned off for diffs, the focused diff scrolls sideways, and stays scrolled as the selection moves and the diff is rendered again",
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
		shell.CreateFileAndAdd("file1", "one\ntwo\n")
		shell.Commit("one")

		long := strings.Repeat("word ", 60)
		shell.UpdateFile("file1", "one "+long+"\ntwo "+long+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- one"),
			).
			OriginX(0).
			// Alt+Right and Alt+Left scroll a third of the pane's width at a time.
			Press(config.Keybinding{"<a-right>"}).
			OriginX(26).
			Press(config.Keybinding{"<a-left>"}).
			OriginX(0).
			Press(config.Keybinding{"<a-left>"}).
			OriginX(0).
			Press(config.Keybinding{"<a-right>"}).
			Press(config.Keybinding{"<a-right>"}).
			OriginX(52).
			SelectNextItem().
			SelectedLines(
				Contains("- two"),
			).
			OriginX(52).
			Tap(func() {
				t.Views().Main().Press(config.Keybinding{"t"})
				t.Views().Menu().Press(config.Keybinding{"d"}).Press(config.Keybinding{"+"})
			}).
			Tap(func() {
				t.ExpectToast(Equals("Showing 4 lines around changes"))
			}).
			SelectedLines(
				Contains("- two"),
			).
			OriginX(52).
			// Rendering the diff again keeps the scroll position, and the selection.
			Tap(func() {
				t.GlobalPress(config.Keybinding{"<f5>"})
			}).
			SelectedLines(
				Contains("- two"),
			).
			OriginX(52).
			// Leaving the view gives up the horizontal scroll position.
			PressEscape()

		t.Views().Files().
			IsFocused()

		t.Views().Main().
			OriginX(0)
	},
})

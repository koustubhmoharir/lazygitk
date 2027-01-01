package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var NoSelectionOverABinaryDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A diff with nothing selectable in it, a binary file's, shows no selection, however it came to be showing",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("text", "one\ntwo\nthree\n")
		shell.CreateFileAndAdd("binary", "\x00one\x00two\x00")
		shell.Commit("one")

		shell.UpdateFile("text", "one\nTWO\nthree\n")
		shell.UpdateFile("binary", "\x00one\x00TWO\x00")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// git says only that the file differs, so there is nothing to select — and a
		// refresh, which renders the same diff again, doesn't make one appear.
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("binary")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectionIsHidden().
			Tap(func() {
				t.GlobalPress(config.Keybinding{"<f5>"})
			}).
			SelectionIsHidden()

		// The same when acting on a diff of several files leaves nothing selectable in
		// it: staging the text file's only change leaves the binary one behind.
		t.Views().Files().
			Focus().
			NavigateToLine(Contains("▼ /")).
			Press(keys.Universal.FocusMainView)

		// The page of both files starts on its header, and the first change is the
		// one below the text file's heading.
		t.Views().Main().
			IsFocused().
			SelectionIsActive().
			SelectedLines(
				Contains("repo"),
			).
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- two"),
			).
			Tap(func() {
				// The built-in view compares the working tree with the commit, so staging the text
				// file would not take its change out of the page; committing it does.
				t.Shell().GitAdd("text")
				t.Shell().Commit("text")
				t.GlobalPress(config.Keybinding{"<f5>"})
			}).
			SelectionIsHidden()
	},
})

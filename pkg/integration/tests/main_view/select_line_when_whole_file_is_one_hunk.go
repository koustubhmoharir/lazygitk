package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectLineWhenWholeFileIsOneHunk = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Focusing a file that is one solid block of additions selects a single line, and the change block toggle (b) selects all of it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.CreateFileAndAdd("added", "one\ntwo\nthree\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("added").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		// Every line of the file is an addition, so focusing selects its first line alone;
		// the whole block is selected only when asked for.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+ one"),
			).
			Press(config.Keybinding{"b"}).
			SelectedLines(
				Contains("+ one"),
				Contains("+ two"),
				Contains("+ three"),
			)
	},
})

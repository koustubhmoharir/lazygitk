package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DiscardFromACommitOnlyWhereItCanBeRewritten = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x does nothing over a stash entry's diff, which is read-only, nor over the custom patch itself",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("first commit")

		shell.UpdateFile("file1", "one\nTWO\nthree\n")
		shell.Stash("a stashed change")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A stash entry's diff is read-only, so x does nothing over it: no prompt and no error.
		t.Views().Stash().
			Focus().
			Lines(
				Contains("a stashed change").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("- two")).
			Press(config.Keybinding{"x"})

		t.Views().Confirmation().IsInvisible()
		t.Views().Main().
			IsFocused().
			Content(Contains("+ TWO"))

		// The pane previewing the patch shows the patch's own lines, which are not the
		// commit's to discard; g h t takes them back out of the patch instead. x is not
		// offered there, so it does nothing. Enter opens the file, whose lines can go into
		// the patch.
		t.Views().Main().
			IsFocused().
			PressEnter().
			IsFocused().
			NavigateToLine(Contains("- two")).
			Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.Views().Menu().Press(config.Keybinding{"t"})
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"d"})

		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			).
			Press(config.Keybinding{"x"})

		t.Views().Confirmation().IsInvisible()
		t.Views().Secondary().
			IsFocused().
			Content(Contains("-two"))
	},
})

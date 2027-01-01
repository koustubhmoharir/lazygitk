package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepOneComparisonWhenAlwaysSplit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Configured to always split the diff, a file still has one built-in view of its comparisons, which stays as it is when its staged changes are committed from outside",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Gui.SplitDiff = "always"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("one")
		shell.UpdateFileAndAdd("file1", "one\nSTAGED\ntwo\nthree\nfour\nfive\n")
		shell.UpdateFile("file1", "one\nSTAGED\ntwo\nthree\nUNSTAGED\nfour\nfive\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)
		// A working file is one view of its comparisons, however the diff is split: the
		// second pane that the setting asks for is not a part of the built-in view.
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().
			SelectedTab(MatchesRegexp(` vs Stgd$`)).
			Content(Contains("+ STAGED"))
		t.Views().Secondary().
			IsInvisible()

		// Nothing lazygit did empties the staged comparison here: the commit is made
		// outside it, and the refresh finds the comparison without changes.
		t.Shell().Commit("two")
		t.GlobalPress(keys.Universal.Refresh)

		t.Views().Main().
			IsFocused().
			SelectedTab(MatchesRegexp(` vs Stgd$`)).
			Content(Contains("No changes between Committed and Staged"))
		t.Views().Secondary().
			IsInvisible()
	},
})

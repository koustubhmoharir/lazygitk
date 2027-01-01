package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FocusFollowsAPaneEmptiedFromOutside = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Committing the staged changes outside lazygit empties the staged comparison, which stays as it is, and the view keeps its place",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("one")
		// One change on each side, so the file has a comparison of each.
		shell.UpdateFileAndAdd("file1", "one\nSTAGED\ntwo\nthree\nfour\nfive\n")
		shell.UpdateFile("file1", "one\nSTAGED\ntwo\nthree\nUNSTAGED\nfour\nfive\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().
			SelectedTab(MatchesRegexp(` vs Stgd$`)).
			Content(Contains("+ STAGED")).
			Content(DoesNotContain("+ UNSTAGED"))

		// Nothing lazygit did empties the staged side here: the commit is made outside it, and
		// the refresh finds the comparison without changes.
		t.Shell().Commit("two")
		t.GlobalPress(keys.Universal.Refresh)

		// The comparison says it has no changes, and stays the one that was shown, rather
		// than switching by itself. The focus stays in the view.
		t.Views().Main().
			IsFocused().
			SelectedTab(MatchesRegexp(` vs Stgd$`)).
			Content(Contains("No changes between Committed and Staged"))

		t.Views().Main().
			Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().
			SelectedTab(Equals("Stgd vs Work")).
			Content(Contains("+ UNSTAGED")).
			Content(DoesNotContain("+ STAGED"))
	},
})

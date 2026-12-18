package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DiscardLinesFromACommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x does nothing over a commit's diff in git's own renderer: the lines stay in the commit, with no prompt",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		// The real keys, with git's own diff, which the commit's diff is shown in.
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "rawGit"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("file1", "one\nTWO\nthree\nFOUR\nfive\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("-two"),
			).
			Press(config.Keybinding{"<shift+down>"}).
			SelectedLines(
				Contains("-two"),
				Contains("+TWO"),
			).
			Press(config.Keybinding{"x"})

		// A commit's diff is read-only, so x has no prompt to give and nothing to change.
		t.Views().Confirmation().IsInvisible()
		t.Views().Main().
			IsFocused().
			Content(Contains("+TWO")).
			Content(Contains("+FOUR")).
			SelectedLines(
				Contains("-two"),
				Contains("+TWO"),
			)
		t.Views().Commits().
			Lines(
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			)
	},
})

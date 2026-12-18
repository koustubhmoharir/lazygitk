package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RawGitRowsUnstaged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In git's own renderer, v b on the added, context and removed rows of the unstaged diff blames the working file, the context line, and the index's line",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "rawGit"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("first")
		shell.UpdateFile("file1", "one\nTWO\nthree\nfive\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("file1")).
			PressEnter()
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+TWO")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: file1 (working file)")).
			SelectedLine(Contains("TWO"))
		t.Views().Blame().PressEscape()

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("three")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			SelectedLine(Contains("three"))
		t.Views().Blame().PressEscape()

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-two")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			SelectedLine(Contains("two"))
	},
})

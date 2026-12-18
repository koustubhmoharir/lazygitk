package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RawGitRowsWholeCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In git's own renderer, v b on rows of a whole commit's diff blames each file as the commit left it, and a renamed file's removed row blames its old path before the commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "rawGit"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a.txt", "alpha\n")
		shell.CreateFileAndAdd("c.txt", "gamma\ndelta\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd("a.txt", "alpha\nADDED\n")
		shell.RunCommand([]string{"git", "mv", "c.txt", "d.txt"})
		shell.UpdateFileAndAdd("d.txt", "gamma\nDELTA\n")
		shell.Commit("two files")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("two files")).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+ADDED")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: a.txt (")).
			Title(Contains("two files")).
			SelectedLine(Contains("ADDED"))
		t.Views().Blame().PressEscape()

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("-delta")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: c.txt (")).
			Title(Contains("first")).
			SelectedLine(Contains("delta"))
	},
})

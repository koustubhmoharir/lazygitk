package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RawGitRowsStaged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In git's own renderer, v b in the pane of the staged diff blames the staged version, and the committed one for a removed row",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{{Type: "rawGit"}}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd("file1", "one\nSTAGED\nthree\n")
		shell.UpdateFile("file1", "one\nSTAGED\nWORKING\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("file1")).
			PressEnter()
		t.Views().Main().IsFocused().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"d"})

		t.Views().Secondary().
			IsFocused().
			NavigateToLine(Contains("+STAGED")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Title(Equals("Blame: file1 (staged)")).
			SelectedLine(Contains("STAGED")).
			PressEscape()

		t.Views().Secondary().
			IsFocused().
			NavigateToLine(Contains("-two")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Title(Contains("first")).
			SelectedLine(Contains("two"))
	},
})

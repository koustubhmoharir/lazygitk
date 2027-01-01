package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

// rawGitRowsPath has a tab. The built-in view does not show such a path, so Git's own diff is shown.
const rawGitRowsPath = "file1\tone"

var RawGitRowsStaged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In git's own diff, v b in the pane of the staged diff blames the staged version, and the committed one for a removed row",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(rawGitRowsPath, "one\ntwo\nthree\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd(rawGitRowsPath, "one\nSTAGED\nthree\n")
		shell.UpdateFile(rawGitRowsPath, "one\nSTAGED\nWORKING\n")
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
			Title(Contains("Blame: file1").Contains("(staged)")).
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

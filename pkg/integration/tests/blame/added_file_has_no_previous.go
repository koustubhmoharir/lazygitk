package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AddedFileHasNoPrevious = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a line whose commit added the file is crossed out, and says so",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("added.txt", "one\ntwo\n")
		shell.Commit("add the file")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("add the file")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("added.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: added.txt (")).
			NavigateToLine(Contains("one"))

		t.Views().Blame().Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.ExpectToast(Equals("Disabled: This commit added the file"))
		t.Views().Menu().PressEscape()
		t.Views().Blame().IsFocused()
	},
})

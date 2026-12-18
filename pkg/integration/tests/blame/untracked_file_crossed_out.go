package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var UntrackedFileCrossedOut = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "An untracked file's v b is crossed out with the reason, and does not open a blame",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "one\n")
		shell.Commit("first")
		shell.CreateFile("untracked.txt", "new\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("untracked.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.ExpectToast(Equals("Disabled: An untracked file has no history"))
		t.Views().Menu().PressEscape()
		t.Views().Files().IsFocused()
	},
})

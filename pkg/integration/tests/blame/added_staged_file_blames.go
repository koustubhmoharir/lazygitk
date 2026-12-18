package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AddedStagedFileBlames = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A file added and staged, with no commit yet, blames: git blames its lines as not committed yet",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "one\ntwo\n")
		shell.Commit("first")
		shell.CreateFileAndAdd("new.txt", "alpha\nbeta\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("new.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: new.txt (")).
			Content(Contains("alpha")).
			Content(Contains("Not committed yet"))
	},
})

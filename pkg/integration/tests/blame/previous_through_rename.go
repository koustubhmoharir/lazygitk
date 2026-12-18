package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PreviousThroughRename = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "After a rename, v b blames a line under the path the file had in the commit before, and Escape returns under the new path",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shared.SetupBlameHistory(shell)
		shell.RunCommand([]string{"git", "mv", "notes.txt", "other.txt"})
		shell.Commit("rename")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "other.txt")
		t.Views().Blame().
			Title(Contains("Blame: other.txt (")).
			NavigateToLine(Contains("bob changed five"))

		t.Views().Blame().Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			Title(Contains("Blame: notes.txt (")).
			SelectedLine(Contains("line 5"))

		t.Views().Blame().PressEscape()
		t.Views().Blame().
			Title(Contains("Blame: other.txt (")).
			SelectedLine(Contains("bob changed five"))
	},
})

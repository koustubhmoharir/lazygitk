package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var UncommittedRenamePrevious = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a line not committed yet, in a file renamed in the index, blames the file under its path in HEAD",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shared.SetupBlameHistory(shell)
		shell.RunCommand([]string{"git", "mv", "notes.txt", "other.txt"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "other.txt")
		t.Views().Blame().NavigateToLine(Contains("working fifteen"))

		t.Views().Blame().Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			Title(Contains("Blame: notes.txt (")).
			Title(Contains("second")).
			SelectedLine(Contains("line 15"))
	},
})

package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DetachedHeadBlame = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With HEAD detached, the blame of a file's commit and its uncommitted line still take their previous version from HEAD",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shared.SetupBlameHistory(shell)
		shell.RunCommand([]string{"git", "checkout", "--detach"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("working fifteen")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.Views().Blame().
			Title(Contains("Blame: notes.txt (")).
			Title(Contains("second")).
			SelectedLine(Contains("line 15"))
	},
})

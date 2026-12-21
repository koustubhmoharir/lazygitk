package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var EditAfterRename = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "e on a line of a renamed working file opens the working file, at the line, though the line's commit has the old path",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().OS.EditAtLine = "echo {{filename}}:{{line}} > edit-command"
	},
	SetupRepo: func(shell *Shell) {
		shared.SetupBlameHistory(shell)
		shell.RunCommand([]string{"git", "mv", "notes.txt", "other.txt"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "other.txt")
		t.Views().Blame().NavigateToLine(Contains("│ 1 line 1")).
			Press(config.Keybinding{"e"})
		t.Views().Menu().Press(config.Keybinding{"e"})

		t.FileSystem().FileContent("edit-command", Contains("/other.txt:1\n"))
	},
})

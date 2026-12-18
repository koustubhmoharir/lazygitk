package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffDetachedHead = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With HEAD detached, the built-in view compares a working file with the commit, rather than showing all of it as added",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "alpha\nbeta\ngamma\n")
		shell.Commit("first")
		shell.RunCommand([]string{"git", "checkout", "--detach"})
		shell.UpdateFile("notes.txt", "alpha\nchanged\ngamma\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().
			Content(Contains("- beta")).
			Content(Contains("+ changed")).
			Content(DoesNotContain("+ alpha"))
	},
})

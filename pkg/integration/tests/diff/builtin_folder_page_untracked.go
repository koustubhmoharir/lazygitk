package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPageUntracked = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A folder's page lists an untracked file with its lines as added",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.CreateFile("src/new.txt", "fresh\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("src"))
		pressEditPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		t.Views().Files().PressEnter()

		t.Views().Main().
			IsFocused().
			Content(Contains("? src/new.txt")).
			Content(Contains("+ fresh"))
		// The working file of the untracked one is the whole diff, and is not in the index.
		t.Views().Main().
			Content(DoesNotContain("No changes between"))
	},
})

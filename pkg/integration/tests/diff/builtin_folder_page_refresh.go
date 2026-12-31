package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPageRefresh = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A refresh of a folder's page draws it again with the same line selected, and lists a file that has changed since",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("src/a.txt", notesWith("changed five", "line 15"))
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
			NavigateToLine(Contains("changed five"))

		// A file that changes while the page is shown is listed by the refresh, and the line stays.
		t.Shell().CreateFile("src/b.txt", "new\n")
		t.Views().Main().Press(config.Keybinding{"<f5>"})
		t.Views().Main().
			IsFocused().
			Content(Contains("b.txt")).
			SelectedLine(Contains("changed five"))
	},
})

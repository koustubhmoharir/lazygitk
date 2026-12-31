package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPageOpen = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter on a file of a folder's page opens the file's diff on the same line, and Escape goes back to the page at the line it was left",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("src/a.txt", notesWith("changed five", "line 15"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("src"))
		pressEditPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		// Enter on a folder focuses the page, as it does for a file.
		t.Views().Files().PressEnter()

		t.Views().Main().
			IsFocused().
			TopLines(Equals("src")).
			NavigateToLine(Contains("changed five")).
			PressEnter()

		// The file is opened in its own view, with the Files selection on it, and the line is kept.
		t.Views().Main().IsFocused()
		t.Views().Files().SelectedLine(Contains("a.txt"))
		t.Views().Main().Content(Contains("changed five"))

		// Escape goes back to the folder's page, where the line was left.
		t.Views().Main().PressEscape()
		t.Views().Main().
			IsFocused().
			Content(Contains("src")).
			SelectedLine(Contains("changed five"))
		t.Views().Files().SelectedLine(Contains("src"))
	},
})

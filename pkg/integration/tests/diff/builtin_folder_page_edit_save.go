package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPageEditSave = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A file opened from a folder's page is edited and saved there, and Escape goes back to the page at the line it was left, which shows the saved change",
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
			NavigateToLine(Contains("changed five")).
			PressEnter()
		t.Views().Main().IsFocused()

		// Enter on the file's row opens the diff editor on its line, where a letter is typed.
		t.Views().Main().PressEnter()
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})

		// Escape leaves the editor for the file's diff, and Escape again goes back to the folder's page.
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused()
		t.Views().Main().PressEscape()
		t.Views().Main().
			IsFocused().
			TopLines(Equals("src")).
			SelectedLine(Contains("Xchanged five"))

		t.FileSystem().FileContent("src/a.txt", Equals(notesWith("Xchanged five", "line 15")))
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPageEditEscape = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Escape from a file opened from a folder's page with unsaved edits asks first; Discard drops the edits and goes back to the page at its place",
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

		// x takes the committed line 5 into the working file as an unsaved edit.
		t.Views().Main().
			NavigateToLine(Contains("- line 5")).
			Press(config.Keybinding{"x"})

		// Escape asks before it leaves the edit, and Cancel stays in the file.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes to Working")).
			Select(Contains("Cancel, and keep editing")).
			Confirm()
		t.Views().Main().
			IsFocused().
			Content(Contains("line 5"))

		// Discard drops the edit and goes back to the folder's page, where the line was left.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes to Working")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Main().
			IsFocused().
			TopLines(Equals("src")).
			SelectedLine(Contains("changed five"))

		// Nothing was written.
		t.FileSystem().FileContent("src/a.txt", Equals(notesWith("changed five", "line 15")))
	},
})

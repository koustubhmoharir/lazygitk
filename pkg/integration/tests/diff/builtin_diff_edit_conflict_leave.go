package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditConflictLeave = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving with Save while the working file changed outside: the save is refused by its own question, Cancel there keeps the view in the editor with the edit, and the outside change is not overwritten",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("line 5", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})

		// Another program changes the file after the view read it.
		t.Shell().UpdateFile("notes.txt", notesWith("outside five", "outside fifteen"))

		// Escape asks; Save is refused by the conflict question, and Cancel there keeps the editor.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("1 → Save")).
			Confirm()
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Content(Contains("The working file has changed since you started editing.")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Main().Content(DoesNotContain("- line 15")).Content(Contains("+ unstaged fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("outside five", "outside fifteen")))
	},
})

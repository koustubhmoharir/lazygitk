package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditConflict = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Saving a side that changed on disk since the built-in view loaded it asks: Cancel keeps the edit, and Overwrite writes it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		externalChange := notesWith("staged five", "changed by someone else")
		ourSave := notesWith("staged five", "line 15\nunstaged fifteen")

		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})

		// Another program changes the file after the view loaded it.
		t.Shell().UpdateFile("notes.txt", externalChange)

		// Saving asks, and Cancel keeps the edit and leaves the external change alone.
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Content(Contains("The working file has changed since you started editing.")).
			Select(Contains("Keep editing")).
			Confirm()
		t.FileSystem().FileContent("notes.txt", Equals(externalChange))
		t.Views().Main().Content(Contains("unstaged fifteen"))

		// Saving again, and Overwrite writes the edit over the external change.
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Content(Contains("The working file has changed since you started editing.")).
			Select(Contains("Overwrite it with your edits")).
			Confirm()
		t.FileSystem().FileContent("notes.txt", Equals(ourSave))
	},
})

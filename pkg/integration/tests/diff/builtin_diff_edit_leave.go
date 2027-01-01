package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeave = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving the built-in view of a working file with unsaved edits asks first: Cancel keeps the editing, and Discard drops the edits without touching the file or the index",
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
		savedWorking := notesWith("staged five", "unstaged fifteen")
		stagedOnly := notesWith("staged five", "line 15")

		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})

		// Escape asks before leaving, and Cancel stays in the view with the edit.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.Views().Main().Content(Contains("unstaged fifteen"))
		pressEditPath(t, t.Views().Main(), "z", "r")

		// Escape again, and Discard drops the edit and leaves the view.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Files().IsFocused()

		// Neither the file nor the index was written.
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(stagedOnly))
	},
})

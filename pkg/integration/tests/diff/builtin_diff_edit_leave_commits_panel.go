package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveCommitsPanel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pressing 4 (Commits) with unsaved edits in the built-in view of a working file asks once; Cancel keeps the view, the edit and the file, and leaves Files beneath the view; the next Escape with the edit still there reaches Files once the edit is discarded",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("committed five", "line 15"))
		shell.Commit("second")
		shell.UpdateFile("notes.txt", notesWith("committed five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		savedWorking := notesWith("committed five", "unstaged fifteen")

		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(DoesNotContain("- line 15"))

		// 4 moves the focus to Commits, and the question is asked once. Cancel keeps the view in focus.
		t.Views().Main().Press(config.Keybinding{"4"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Main().Content(DoesNotContain("- line 15"))

		// Escape asks again. Discard drops the edit, and the focus goes to Files, which is beneath the
		// view.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Files().IsFocused()
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
	},
})

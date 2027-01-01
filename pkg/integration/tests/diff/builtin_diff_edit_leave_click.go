package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveClick = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Clicking another file while the built-in view of a working file has unsaved edits asks once: Cancel keeps the file selected and the edit, and Discard selects the other file and shows it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", "alpha\n")
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("line 5", "unstaged fifteen"))
		shell.UpdateFile("other.txt", "beta\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(DoesNotContain("- line 15"))

		// Cancel: the click is not carried out, so notes.txt stays selected with the view on it.
		t.Views().Files().FocusInAndClick(1, 2)
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Files().SelectedLine(Contains("notes.txt"))
		t.Views().Main().Content(DoesNotContain("- line 15"))

		// Discard: other.txt is selected and its own diff is shown, with no trace of the dropped edit.
		t.Views().Files().FocusInAndClick(1, 2)
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Files().SelectedLine(Contains("other.txt"))
		t.Views().Main().Content(Contains("- alpha")).Content(Contains("+ beta")).Content(DoesNotContain("unstaged fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("line 5", "unstaged fifteen")))
	},
})

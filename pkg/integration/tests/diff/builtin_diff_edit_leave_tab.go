package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveTab = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ctrl+PageDown changes the comparison of a working file with unsaved edits, and asks once: Cancel keeps the comparison and the edit, and Save writes the side and shows the next comparison",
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
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(DoesNotContain("- line 15"))

		// Ctrl+PageDown asks once. Cancel keeps Committed ↔ Working, with the edit on screen.
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Main().Content(DoesNotContain("- line 15")).Content(Contains("unstaged fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "unstaged fifteen")))

		// Ctrl+PageDown again: Save writes the working side, and the next comparison, Committed ↔ Staged, shows
		// the staged version, which has no unstaged line.
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("1 → Save")).
			Confirm()
		t.Views().Main().Content(Contains("+ staged five")).Content(DoesNotContain("unstaged fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "line 15\nunstaged fifteen")))
	},
})

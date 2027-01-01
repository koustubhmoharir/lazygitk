package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveCommitsDiscard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "After Cancel on a panel switch, the edit still works; a second leave by 4 with Discard shows the commit's diff with Commits focused, and the working file and index are untouched",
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

		t.Views().Main().Press(config.Keybinding{"4"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()

		// The edit is still the one on screen, and x keeps editing the file.
		t.Views().Main().Content(DoesNotContain("- line 15"))
		t.Views().Main().NavigateToLine(Contains("+ unstaged fifteen"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Committed and Working"))

		// Escape asks, and Cancel keeps the view.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()

		// 4 asks again; Discard shows the commit's diff with Commits focused.
		t.Views().Main().Press(config.Keybinding{"4"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Commits().IsFocused()
		t.Views().Main().
			Title(Equals("Commit")).
			Content(Contains("1 file changed +1 -1")).
			Content(Contains("committed five")).
			Content(DoesNotContain("unstaged fifteen"))

		// Nothing was written, and the index still has the staged version of the commit's line.
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("committed five", "line 15")))
	},
})

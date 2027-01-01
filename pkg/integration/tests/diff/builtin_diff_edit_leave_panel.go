package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeavePanel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving the built-in view of a working file by its panel number asks once: Cancel puts the focus back in the view with the edit and the same line, and Discard leaves it and drops the edit",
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
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(DoesNotContain("- line 15"))
		t.Views().Main().SelectedLines(Contains("+ unstaged fifteen"))

		// Panel 2 is Files: one question, and Cancel keeps the view, its edit and its line.
		t.Views().Main().Press(config.Keybinding{"2"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Main().Content(DoesNotContain("- line 15"))
		t.Views().Main().SelectedLines(Contains("+ unstaged fifteen"))

		// Panel 2 again, and Discard leaves the view. The view is drawn again without the dropped edit.
		t.Views().Main().Press(config.Keybinding{"2"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Files().IsFocused()
		t.Views().Main().Content(Contains("- line 15"))

		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(stagedOnly))
	},
})

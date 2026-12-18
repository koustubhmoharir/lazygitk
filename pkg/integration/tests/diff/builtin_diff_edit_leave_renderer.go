package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveRenderer = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d n leaves the built-in view with unsaved edits, and asks once: Cancel keeps the renderer and the edit, and Discard shows the plain diff without the dropped edit",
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

		pressEditPath(t, t.Views().Main(), "t", "d", "n")
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes to Working")).
			Select(Contains("Cancel, and keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Main().Content(DoesNotContain("- line 15")).Content(Contains("unstaged fifteen"))

		// Discard: the plain diff is shown, without the dropped edit, which is the working file's own
		// line in plain form.
		pressEditPath(t, t.Views().Main(), "t", "d", "n")
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes to Working")).
			Select(Contains("Discard")).
			Confirm()
		t.ExpectToast(Equals("Diff renderer: (default) (1 of 2)"))
		t.Views().Main().Content(Contains("-line 15")).Content(Contains("+unstaged fifteen"))

		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(stagedOnly))
	},
})

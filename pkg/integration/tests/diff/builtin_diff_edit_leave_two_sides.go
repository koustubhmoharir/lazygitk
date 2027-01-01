package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveTwoSides = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With both sides of Staged and Working unsaved, leaving the built-in view asks once per side; Cancel in the second question changes nothing: both edits stay on screen and neither file nor index is written",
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
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})

		// Staged gets the working line after its own line 15, so the Staged side is unsaved.
		t.Views().Main().Press(config.Keybinding{"<f6>"})
		t.Views().Main().NavigateToLine(Contains("+ unstaged fifteen"))
		t.Views().Main().Press(config.Keybinding{"x"})

		// Working takes the staged line 15 back, so the Working side is unsaved too and the two
		// sides agree.
		t.Views().Main().Press(config.Keybinding{"<f6>"})
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Staged and Working"))

		// Escape asks about the first unsaved side: Discard it. Then the second: Cancel.
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Discard")).
			Confirm()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the staged version?")).
			Select(Contains("Keep editing")).
			Confirm()

		// Cancel in the second question changes nothing: the focus stays in the view, both edits
		// are on screen, and nothing is written.
		t.Views().Main().IsFocused()
		t.Views().Main().Content(Contains("No changes between Staged and Working"))
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(stagedOnly))
	},
})

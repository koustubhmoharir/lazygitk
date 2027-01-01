package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditCommittedOutside = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When another program commits the edited file so that it has no changes, F5 asks about the unsaved edit once: Cancel keeps the edit on screen, and Discard leaves the view",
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
		t.Views().Main().Content(DoesNotContain("- line 15"))

		// Another program commits the file as it is on disk, so the file has no changes left and drops
		// out of Files when refreshed.
		t.Shell().RunShellCommand("git commit -qam other")

		t.Views().Main().Press(config.Keybinding{"<f5>"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().Content(Contains("+ line 15")).Content(DoesNotContain("- line 15"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("line 5", "unstaged fifteen")))

		t.Views().Main().Press(config.Keybinding{"<f5>"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Main().Content(Contains("No changed files"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("line 5", "unstaged fifteen")))
	},
})

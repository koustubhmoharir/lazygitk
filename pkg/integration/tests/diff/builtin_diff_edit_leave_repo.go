package diff

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditLeaveRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving the built-in view of a working file for the Status panel with unsaved edits asks once, Cancel keeps the view, and after Save the repository can be switched from Status",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		setupBuiltinEditConfig(cfg)
		otherRepo, _ := filepath.Abs("../other")
		cfg.GetAppState().RecentRepos = []string{otherRepo}
	},
	SetupRepo: func(shell *Shell) {
		shell.CloneNonBare("other")

		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})

		// Status is the panel of the repository switch. Leaving to it asks once; Cancel stays here.
		t.Views().Main().Press(config.Keybinding{"1"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Main().Content(DoesNotContain("- line 15")).Content(Contains("unstaged fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "unstaged fifteen")))

		// Save writes the side, and Status has the focus, from where the repository is switched.
		t.Views().Main().Press(config.Keybinding{"1"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("1 → Save")).
			Confirm()
		t.Views().Status().IsFocused()
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "line 15\nunstaged fifteen")))

		pressEditPath(t, t.Views().Status(), "s", "r")
		t.ExpectPopup().Menu().Title(Equals("Recent repositories")).
			Select(Contains("other")).
			Confirm()
		t.ExpectToast(Equals("Opened other"))
		t.Views().Status().Content(Contains("other → master"))
	},
})

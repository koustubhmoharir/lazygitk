package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditRefreshOutside = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "After a saved edit, an outside change and a refresh (F5) show the new content with no edits, and the undo history is gone: z u has nothing to undo",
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
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("line 5", "line 15\nunstaged fifteen")))

		// The file changes outside, and the refresh shows it with no edits.
		t.Shell().UpdateFile("notes.txt", notesWith("outside five", "outside fifteen"))
		t.Views().Main().Press(config.Keybinding{"<f5>"})
		t.Views().Main().Content(Contains("+ outside fifteen")).Content(DoesNotContain("unstaged fifteen"))
		t.Views().Main().Subtitle(DoesNotContain("saving deletes the file from disk"))

		// The undo history of the saved edit is gone with the old content.
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.ExpectToast(Equals("Disabled: Nothing to undo in the working file."))
		t.Views().Main().Content(Contains("+ outside fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("outside five", "outside fifteen")))
	},
})

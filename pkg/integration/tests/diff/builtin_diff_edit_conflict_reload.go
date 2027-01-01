package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditConflictReload = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When the working file changed since the built-in view read it, Ctrl+S asks; Reload drops the edit and shows the outside change, and the file keeps that change",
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

		t.Shell().UpdateFile("notes.txt", notesWith("outside five", "outside fifteen"))

		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Content(Contains("The working file has changed since you started editing.")).
			Select(Contains("Reload it and lose your edits")).
			Confirm()
		t.Views().Main().Content(Contains("outside five")).Content(DoesNotContain("unstaged fifteen"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("outside five", "outside fifteen")))
	},
})

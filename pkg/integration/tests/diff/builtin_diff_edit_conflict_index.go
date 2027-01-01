package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditConflictIndex = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When the index changed since the built-in view read the Staged side, Ctrl+S asks; Reload drops the edit and shows the outside change, and the index keeps that change",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().NavigateToLine(Contains("- line 5"))
		t.Views().Main().Press(config.Keybinding{"<shift+down>"})
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Committed and Staged"))

		// Another program stages a different change to the file.
		t.Shell().RunShellCommand(`git add notes.txt`)
		t.Shell().UpdateFileAndAdd("notes.txt", notesWith("outside five", "line 15"))

		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Content(Contains("The staged version has changed since you started editing.")).
			Select(Contains("Reload it and lose your edits")).
			Confirm()
		t.Views().Main().Content(Contains("outside five")).Content(DoesNotContain("No changes between"))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("outside five", "line 15")))
	},
})

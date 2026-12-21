package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditRefreshKeeps = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A refresh (F5) with unsaved edits in the built-in view keeps the edits and their rows; nothing is written to the file",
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
		t.Views().Main().Content(DoesNotContain("- line 15")).Content(Contains("+ unstaged fifteen"))

		t.Views().Main().Press(config.Keybinding{"<f5>"})
		t.Views().Main().Content(DoesNotContain("- line 15")).Content(Contains("+ unstaged fifteen"))

		// The edit is still undoable, which shows the history was kept.
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.Views().Main().Content(Contains("- line 15"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("line 5", "unstaged fifteen")))
	},
})

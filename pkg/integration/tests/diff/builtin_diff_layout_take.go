package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLayoutTake = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Side by side, one x on a changed row of Committed and Working restores the committed line and removes the working one, as an unsaved edit that Ctrl+S writes to the file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupWideBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("line 5", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		savedWorking := notesWith("line 5", "unstaged fifteen")
		committed := notesWith("line 5", "line 15")

		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("unstaged fifteen"))

		// x restores the committed line, so both sides are the same, and the view says there are no changes.
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Committed and Working"))

		// Nothing reaches the file until Ctrl+S, which writes the restored line.
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(committed))
	},
})

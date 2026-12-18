package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLayoutStagedClick = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Side by side in Staged and Working, a click in the Staged column makes Staged the side that x and Ctrl+S act on, so x stages the working line and Ctrl+S writes the index",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupWideBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "one\ntwo\nthree\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", "one\nstaged\nthree\n")
		shell.UpdateFile("notes.txt", "one\nunstaged\nthree\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")

		// Committed and Staged, then Staged and Working.
		pressEditPath(t, t.Views().Main(), "t", "n", "d")
		pressEditPath(t, t.Views().Main(), "t", "n", "d")
		t.Views().Main().SelectedTab(Equals("Staged ↔ Working"))

		// The changed row is the second one. A click in its left column makes Staged the side that x acts on.
		t.Views().Main().Click(2, 1)
		t.Views().Main().Press(config.Keybinding{"x"})

		// Nothing reaches the index until Ctrl+S, and the working file keeps its line.
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals("one\nstaged\nthree\n"))
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals("one\nunstaged\nthree\n"))
		t.FileSystem().FileContent("notes.txt", Equals("one\nunstaged\nthree\n"))
	},
})

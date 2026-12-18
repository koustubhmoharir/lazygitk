package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditStage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In Staged and Working, F6 makes the index the side that is edited, and x takes the selected range of the working file into it: only the index changes, and only on Ctrl+S",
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
		t.Views().Main().Press(config.Keybinding{"<tab>"})
		t.Views().Main().Press(config.Keybinding{"<tab>"})
		t.Views().Main().SelectedTab(Equals("Staged ↔ Working"))

		// The working file is the side edited first. F6 makes the index the one edited.
		t.Views().Main().Press(config.Keybinding{"<f6>"})
		t.Views().Main().Subtitle(Contains("editing Staged"))

		// The deleted and the added row are one change: the range takes the working line into the index,
		// in place of the staged one, and the two sides then agree.
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		pressEditPath(t, t.Views().Main(), "t", "h", "r")
		t.Views().Main().
			Press(config.Keybinding{"<down>"}).
			SelectedLines(Contains("- line 15"), Contains("+ unstaged fifteen"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Staged and Working"))

		// The index and the file are untouched until Ctrl+S, which writes only the index.
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(stagedOnly))
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))

		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(savedWorking))
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
	},
})

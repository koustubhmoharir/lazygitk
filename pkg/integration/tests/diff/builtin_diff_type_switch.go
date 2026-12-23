package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeSwitch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In Staged and Working, Enter edits the working side, F6 switches to the staged side at the matching line, and Ctrl+S saves that side to the index, leaving the working file as it was",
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
		openBuiltinWorkingFile(t, "notes.txt")
		// Ctrl+PageDown moves from Committed and Working, through Committed and Staged, to Staged and Working.
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().Content(Contains("unstaged fifteen"))

		t.Views().Main().NavigateToLine(Contains("unstaged fifteen"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"W"})

		// F6 moves to the staged side, where the line it matches is "line 15".
		t.Views().DiffEditor().Press(config.Keybinding{"<f6>"})
		t.Views().DiffEditor().Press(config.Keybinding{"S"})
		t.Views().DiffEditor().Content(Contains("Sline 15"))
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})

		// The index takes the staged side, and the working file keeps its unsaved text as it was.
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("staged five", "Sline 15")))
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
	},
})

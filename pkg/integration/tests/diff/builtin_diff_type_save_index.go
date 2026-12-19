package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeSaveIndex = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Saving the Staged side of the editor writes the index only and leaves the file on disk as it is",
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
		t.Views().Files().IsFocused().NavigateToLine(Contains("notes.txt"))
		pressEditPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Contains("Diff renderer: built-in"))
		t.Views().Files().PressEnter()
		t.Views().Main().IsFocused().NavigateToLine(Contains("+ staged five"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "unstaged fifteen")))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("staged five", "line 15")))
	},
})

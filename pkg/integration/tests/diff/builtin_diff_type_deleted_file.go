package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeDeletedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Typing into a working file that was deleted creates it again when it is saved",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "alpha\nbeta\n")
		shell.Commit("first")
		shell.DeleteFile("notes.txt")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("- beta"))
		t.Views().DiffEditor().Press(config.Keybinding{"n"}).Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals("n"))
	},
})

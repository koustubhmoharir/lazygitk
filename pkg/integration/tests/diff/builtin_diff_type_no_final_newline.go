package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeNoFinalNewline = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A file without a final newline stays without one when the editor saves it: the last line keeps the missing newline",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("bare.txt", "a\nb\nc")
		shell.Commit("first")
		shell.UpdateFile("bare.txt", "a\nb\nC")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "bare.txt")
		t.Views().Main().NavigateToLine(Contains("+ C"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("bare.txt", Equals("a\nb\nXC"))
	},
})

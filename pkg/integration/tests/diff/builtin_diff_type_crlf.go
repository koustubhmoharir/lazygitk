package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeCrlf = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A CRLF file keeps its CRLF line endings when the editor saves it: the edited line ends in CRLF and the other lines are unchanged bytes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("crlf.txt", "a\r\nb\r\nc\r\n")
		shell.Commit("first")
		shell.UpdateFile("crlf.txt", "a\r\nB\r\nc\r\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "crlf.txt")
		t.Views().Main().NavigateToLine(Contains("+ B"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("crlf.txt", Equals("a\r\nXB\r\nc\r\n"))
	},
})

package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var BinaryFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The blame of a binary file says so, instead of drawing its bytes as lines",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "one\n")
		shell.Commit("first")
		shell.CreateFileAndAdd("data.bin", "\x00\x01binary\x02\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("data.bin")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: data.bin (")).
			Content(Contains("Binary file")).
			Content(DoesNotContain("binary\x02"))
	},
})

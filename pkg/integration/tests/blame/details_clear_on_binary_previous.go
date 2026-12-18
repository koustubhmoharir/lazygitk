package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DetailsClearOnBinaryPrevious = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When the blame of a line's previous version is binary, the details pane does not keep the commit of the blame it left",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("data.bin", "\x00\x01binary\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd("data.bin", "x\ny\n")
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("data.bin")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			NavigateToLine(Contains("│2 y"))
		t.Views().Secondary().
			Content(Contains("second"))

		t.Views().Blame().Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.Views().Blame().
			Content(Contains("Binary file"))
		t.Views().Secondary().
			Content(DoesNotContain("second"))
	},
})

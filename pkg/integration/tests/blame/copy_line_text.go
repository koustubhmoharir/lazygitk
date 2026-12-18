package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CopyLineText = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "y d in the blame copies the selected line's text, without its gutter",
	ExtraCmdArgs: []string{},
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		// Emulate the clipboard by writing to a file.
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	// The clipboard command passes the text unquoted, so the line has one word.
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("words.txt", "alpha\nbeta\n")
		shell.Commit("first")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("first")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("words.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().NavigateToLine(Contains("│2 beta"))
		t.Views().Blame().Press(config.Keybinding{"y"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.FileSystem().FileContent("clipboard", Equals("beta"))
	},
})

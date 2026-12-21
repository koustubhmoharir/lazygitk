package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeClipboard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ctrl+C, Ctrl+X and Ctrl+V in the editor use the clipboard: a cut writes the clipboard, a paste inserts it as one change, and z u after Escape undoes the paste",
	ExtraCmdArgs: []string{},
	SetupConfig: func(cfg *config.AppConfig) {
		setupBuiltinEditConfig(cfg)
		// Emulate the clipboard with a file. The commands pass the text unquoted, so it is one word.
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
		cfg.GetUserConfig().OS.ReadFromClipboardCmd = "cat clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("words.txt", "alpha beta gamma\nend\n")
		shell.Commit("first")
		shell.UpdateFile("words.txt", "alpha beta gamma!\nend\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "words.txt")
		t.Views().Main().NavigateToLine(Contains("+ alpha beta gamma!"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()

		// First text cell after the divider and the line number in borderless Full mode.
		const start = 77

		// Ctrl+C copies the word that is double clicked, and the text is left as it is.
		t.Views().DiffEditor().DoubleClick(start+6, 0)
		t.Views().DiffEditor().Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("beta"))
		t.Views().DiffEditor().Content(Contains("alpha beta gamma!"))

		// Ctrl+X cuts "gamma" and writes it to the clipboard, which the paste below then reads.
		t.Views().DiffEditor().DoubleClick(start+12, 0)
		t.Views().DiffEditor().Press(config.Keybinding{"<c-x>"})
		t.FileSystem().FileContent("clipboard", Equals("gamma"))
		t.Views().DiffEditor().Content(Contains("alpha beta !"))

		// Ctrl+V pastes at the start of the line as one change.
		t.Views().DiffEditor().Click(start, 0)
		t.Views().DiffEditor().Press(config.Keybinding{"<c-v>"})
		t.Views().DiffEditor().Content(Contains("gammaalpha beta !"))

		// z u after Escape undoes the paste.
		t.Views().DiffEditor().PressEscape()
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.Views().Main().Content(Contains("alpha beta !")).Content(DoesNotContain("gammaalpha"))
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeRefresh = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A refresh while the diff editor is open keeps the typed text and the editor on the screen, and Escape then shows the edited diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("line five", "line 15"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("+ line five"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"Z"})

		// Refresh the repository. The editor keeps its focus, and its text.
		t.Views().DiffEditor().Press(config.Keybinding{"<f5>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Content(Contains("Zline five"))

		t.Views().DiffEditor().Press(config.Keybinding{"<esc>"})
		t.Views().Main().IsFocused()
		t.Views().Main().Content(Contains("+ Zline five"))
	},
})

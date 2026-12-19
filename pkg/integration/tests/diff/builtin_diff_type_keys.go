package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeKeys = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In the diff editor, letters and symbols are typed rather than running commands, Ctrl+C does not quit, Ctrl+Z undoes the typing, and Escape returns to the diff with the edits kept and Enter goes back to them",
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

		// Keys that are commands elsewhere are typed here, space included.
		for _, key := range []string{"q", "x", "v", "?", "+", " "} {
			t.Views().DiffEditor().Press(config.Keybinding{key})
		}
		t.Views().DiffEditor().Content(Contains("qxv?+ line five"))

		// Ctrl+C copies nothing without a selection, and does not quit.
		t.Views().DiffEditor().Press(config.Keybinding{"<c-c>"})
		t.Views().DiffEditor().IsFocused()

		// Ctrl+Z undoes the typing, back to the text the view opened with.
		t.Views().DiffEditor().Press(config.Keybinding{"<c-z>"})
		t.Views().DiffEditor().Content(DoesNotContain("qxv?+"))
		t.Views().DiffEditor().Content(Contains("line five"))

		// Escape returns to the diff, which is still focused on the edited file. Enter goes back.
		t.Views().DiffEditor().Press(config.Keybinding{"<esc>"})
		t.Views().Main().IsFocused()
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Content(Contains("line five"))
	},
})

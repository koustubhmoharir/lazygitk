package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeSave = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter on a working file's built-in diff opens the editor on the selected line; typed text is saved to the working file with Ctrl+S",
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

		// Enter opens the editor on the working file, with the caret on the selected row's line.
		t.Views().Main().NavigateToLine(Contains("+ line five"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()

		// Typing goes into the line, at its first character.
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Content(Contains("Xline five"))

		// Ctrl+S writes the working file, with its line endings and no added final newline.
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("Xline five", "line 15")))
	},
})

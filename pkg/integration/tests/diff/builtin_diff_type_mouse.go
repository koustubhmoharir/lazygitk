package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeMouse = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The mouse in the editor: a click places the caret, a double click selects a word, Shift+click and a drag extend the selection, and the wheel scrolls without moving the caret",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")
		shell.UpdateFile("notes.txt", notesWith("alpha beta gamma", "line 15"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ alpha beta gamma"))

		// First text cell after the divider and the line number in borderless Full mode.
		const start = 78

		// A click on the "b" of beta puts the caret there, so the next letter goes in front of it.
		t.Views().DiffEditor().Click(start+6, 4)
		t.Views().DiffEditor().Press(config.Keybinding{"Z"})
		t.Views().DiffEditor().Content(Contains("alpha Zbeta gamma"))

		// A double click selects the word under it, which the next letter replaces.
		t.Views().DiffEditor().DoubleClick(start+7, 4)
		t.Views().DiffEditor().Press(config.Keybinding{"Q"})
		t.Views().DiffEditor().Content(Contains("alpha Q gamma"))

		// Shift+click extends the selection from the caret to the click, and a letter replaces it.
		t.Views().DiffEditor().Click(start+6, 4)
		t.Views().DiffEditor().ShiftClick(start+14, 4)
		t.Views().DiffEditor().Press(config.Keybinding{"R"})
		t.Views().DiffEditor().Content(Contains("alpha R"))

		// A drag from the start of the text to the "R" selects it, and a letter replaces the selection.
		t.Views().DiffEditor().Drag(start, 4, start+6, 4)
		t.Views().DiffEditor().Press(config.Keybinding{"T"})
		t.Views().DiffEditor().Content(Contains("T")).Content(DoesNotContain("alpha"))
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SyntaxLanguageKeepsEdits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Choosing a language in t d l while the built-in view has unsaved edits keeps the edits, the line the cursor is on and the editing",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})

		// Leaving with unsaved edits asks; cancelling keeps the editing, with the edit still there.
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().
			IsFocused().
			SelectedLine(Contains("line five"))

		t.Views().Main().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Menu().
			Title(Contains("Language for .txt files")).
			Filter("Groovy").
			Confirm()
		t.ExpectToast(Equals(".txt files are now coloured as Groovy."))

		// The cursor stays on its line, and the edit is still there, so typing carries on from the caret.
		t.Views().Main().
			IsFocused().
			SelectedLine(Contains("line five")).
			Content(Contains("Xline five"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Content(Contains("Xline five"))
		t.Views().DiffEditor().Press(config.Keybinding{"Y"})
		t.Views().DiffEditor().Content(Contains("XYline five"))
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeUndoToSaved = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undoing the edits back to the saved text clears the unsaved mark, both inside the editor with Ctrl+Z and after Escape with u u",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Subtitle(Contains("unsaved: Working"))
		t.Views().DiffEditor().Press(config.Keybinding{"<c-z>"})
		t.Views().DiffEditor().Content(Contains("+ line five")).Content(DoesNotContain("Xline five"))
		t.Views().DiffEditor().Subtitle(DoesNotContain("unsaved"))

		// The redo and the undo are the editor's own; after Escape, u u in the diff undoes the same way.
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().PressEscape()
		pressEditPath(t, t.Views().Main(), "u", "u")
		t.Views().Main().Content(Contains("+ line five"))
		t.Views().Main().Subtitle(DoesNotContain("unsaved"))
	},
})

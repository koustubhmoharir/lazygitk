package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeRefreshEdits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A refresh while the editor has unsaved edits reads the file again but keeps the edits, the caret and the view as they were",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})

		// The file changes on disk, and the refresh keeps the unsaved edit and the caret after it.
		t.Shell().UpdateFile("notes.txt", notesWith("outside five", "outside fifteen"))
		t.Views().DiffEditor().Press(config.Keybinding{"<f5>"})
		t.Views().DiffEditor().Content(Contains("Xline five"))
		t.Views().DiffEditor().Subtitle(Contains("unsaved: Working"))
		t.Views().DiffEditor().Press(config.Keybinding{"Y"})
		t.Views().DiffEditor().Content(Contains("XYline five"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("outside five", "outside fifteen")))
	},
})

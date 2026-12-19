package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeRefreshDisk = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A refresh while the editor is open reads the file again: a side with no edits shows the change on disk, and a side with edits keeps its text",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The file changes on disk while the editor is open with no edits: F5 shows the new text.
		openEditorOn(t, Contains("+ line five"))
		t.Shell().UpdateFile("notes.txt", notesWith("outside five", "outside fifteen"))
		t.Views().DiffEditor().Press(config.Keybinding{"<f5>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Content(Contains("outside five")).Content(DoesNotContain("line five"))
		t.Views().DiffEditor().Subtitle(DoesNotContain("unsaved"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("outside five", "outside fifteen")))

		// Escape, and the diff shows the file as it is now.
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().Content(Contains("+ outside five"))
	},
})

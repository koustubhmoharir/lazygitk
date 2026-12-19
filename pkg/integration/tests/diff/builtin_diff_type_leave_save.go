package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeLeaveSave = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Clicking the Files panel while the editor has unsaved edits asks once, and Save writes the side and leaves the editor",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Content(Contains("Xline five"))

		clickFiles(t)
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes to Working")).
			Select(Contains("→ Save")).
			Confirm()
		t.Views().Files().IsFocused()
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("Xline five", "line 15")))
	},
})

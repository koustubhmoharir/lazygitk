package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeLeaveSave = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving the diff after editing asks once, and Save writes the side and leaves the editor",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Content(Contains("Xline five"))

		t.Views().DiffEditor().PressEscape()
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("→ Save")).
			Confirm()
		t.Views().Files().IsFocused()
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("Xline five", "line 15")))
	},
})

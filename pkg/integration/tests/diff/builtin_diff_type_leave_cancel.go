package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeLeaveCancel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Cancel in the question about leaving returns to the diff, with its caret and text where they were",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})

		t.Views().DiffEditor().PressEscape()
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes to Working")).
			Select(Contains("Cancel, and keep editing")).
			Confirm()
		t.Views().Main().IsFocused()
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Content(Contains("Xline five"))

		// The caret is where the X left it, so the next letter goes after it.
		t.Views().DiffEditor().Press(config.Keybinding{"Y"})
		t.Views().DiffEditor().Content(Contains("XYline five"))
	},
})

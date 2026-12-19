package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeEscapeReturn = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Escape returns from the editor to the diff with the same fold state, and Enter again keeps the caret's line and column when that line is still selected",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"Y"})
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().Content(Contains("+ Yline five"))

		// Enter again: the caret is on the line that the diff has selected, at the same column.
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"Z"})
		t.Views().DiffEditor().Content(Contains("Zline five").Contains("YZline five"))
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeTabKeys = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Tab over selected lines in the editor indents every selected line, and Shift+Tab takes the indent back",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Click(0, 5)
		t.Views().DiffEditor().ShiftClick(30, 6)
		t.Views().DiffEditor().Press(config.Keybinding{"<tab>"})
		t.Views().DiffEditor().Content(Contains("    line five")).Content(Contains("    line 6"))
		t.Views().DiffEditor().Press(config.Keybinding{"<backtab>"})
		t.Views().DiffEditor().Content(Contains("+ line five")).Content(DoesNotContain("    line five"))
	},
})

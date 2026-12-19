package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeUnusedCtrl = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "While the editor has focus, the Ctrl keys it does not use do nothing: the diff's own keys (R, G, T) do not run, and the text and the focus stay as they are",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"<c-r>"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-g>"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-t>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Content(Contains("+ line five")).Content(DoesNotContain("+ line five\n+ "))
		t.Views().DiffEditor().Subtitle(DoesNotContain("unsaved"))
	},
})

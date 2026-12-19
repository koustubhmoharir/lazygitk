package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeHeader = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The editor has the title, the tabs and the subtitle of the focused diff; the subtitle says which side has unsaved edits, and a click on a tab asks before it leaves the editor",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().
			Title(Contains("Committed ↔ Working")).
			Tabs("Committed ↔ Working", "Committed ↔ Staged", "Staged ↔ Working").
			SelectedTab(Contains("Committed ↔ Working")).
			Subtitle(DoesNotContain("unsaved"))

		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Subtitle(Contains("unsaved: Working"))

		// A click on the second tab leaves the editor for that comparison, and asks first.
		t.Views().DiffEditor().Click(30, -1)
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes to Working")).
			Select(Contains("→ Discard")).
			Confirm()
		t.Views().Main().IsFocused().
			Title(Contains("Committed ↔ Staged")).
			SelectedTab(Contains("Committed ↔ Staged"))
	},
})

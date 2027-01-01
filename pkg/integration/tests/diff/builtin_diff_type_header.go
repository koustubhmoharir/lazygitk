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
			Tabs(t.Git().GetCommitHash("HEAD")[:8]+" vs Work", t.Git().GetCommitHash("HEAD")[:8]+" vs Stgd", "Stgd vs Work").
			SelectedTab(Contains(t.Git().GetCommitHash("HEAD")[:8] + " vs Work")).
			Subtitle(DoesNotContain("unsaved"))

		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Subtitle(Contains("unsaved: Working"))

		// A click on the second tab leaves the editor for that comparison, and asks first.
		t.Views().DiffEditor().Click(40, -1)
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to the working file?")).
			Select(Contains("→ Discard")).
			Confirm()
		t.Views().Main().IsFocused().
			Title(Contains("Committed ↔ Staged")).
			SelectedTab(Contains(t.Git().GetCommitHash("HEAD")[:8] + " vs Stgd"))
	},
})

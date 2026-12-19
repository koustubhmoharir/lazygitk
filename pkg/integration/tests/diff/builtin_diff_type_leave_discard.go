package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeLeaveDiscard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Clicking the Files panel while the editor has unsaved edits asks once, and Discard leaves the editor and drops the edits",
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
			Select(Contains("Discard")).
			Confirm()
		t.Views().Files().IsFocused()
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("line five", "line 15")))

		// Enter again, from the diff that is shown, opens the editor on the file as it is on disk.
		t.Views().Files().PressEnter()
		t.Views().Main().IsFocused().NavigateToLine(Contains("+ line five"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().Content(DoesNotContain("Xline five"))
	},
})

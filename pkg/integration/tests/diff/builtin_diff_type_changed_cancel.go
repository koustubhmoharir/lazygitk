package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeChangedCancel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ctrl+S in the editor, when the side changed on disk since it was loaded, asks; Cancel keeps the edit and the file as it is on disk",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo:    editorSetupRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})

		t.Shell().UpdateFile("notes.txt", notesWith("changed outside", "line 15"))
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.ExpectPopup().Menu().
			Title(Equals("File changed")).
			Content(Contains("The working file has changed since you started editing.")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Content(Contains("Xline five"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("changed outside", "line 15")))
	},
})

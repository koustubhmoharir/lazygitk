package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeChangedOverwrite = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ctrl+S in the editor, when the side changed on disk since it was loaded, asks; Overwrite writes the edit over the other change and the editor stays",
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
			Select(Contains("Overwrite it with your edits")).
			Confirm()
		t.Views().DiffEditor().IsFocused()
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("Xline five", "line 15")))
		t.Views().DiffEditor().Content(Contains("Xline five"))
	},
})

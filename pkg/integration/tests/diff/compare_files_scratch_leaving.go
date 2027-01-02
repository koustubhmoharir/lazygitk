package diff

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesScratchLeaving = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "leaving n s asks about each unsaved side: Escape in the name prompt keeps every side's text, a discarded one too; a side saved on the way out gets its file, and the next n s starts empty",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCompareFilesConfig,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		absolute, _ := filepath.Abs(".")
		unsaved := func(name string, choice string) {
			t.ExpectPopup().Menu().
				Title(Equals("Unsaved changes")).
				Content(Contains("Save the changes to " + name + "?")).
				Select(Contains(choice)).
				Confirm()
		}

		openScratch(t)
		typeInEditor(t, "new")
		t.Views().DiffEditor().Press(config.Keybinding{"<f6>"})
		typeInEditor(t, "old")
		t.Views().DiffEditor().PressEscape()

		// The active side, the left one, is asked about first.
		t.Views().Main().IsFocused().PressEscape()
		unsaved("Untitled left", "Discard")
		unsaved("Untitled right", "→ Save")
		t.ExpectPopup().Prompt().Title(Equals("Save Untitled right as")).Cancel()
		t.Views().Main().IsFocused().
			Title(Equals("Untitled left* ↔ Untitled right*")).
			Content(Contains("old").Contains("new"))

		// Every side is answered first, and then the saves ask for their names.
		t.Views().Main().PressEscape()
		unsaved("Untitled left", "→ Save")
		unsaved("Untitled right", "→ Save")
		t.ExpectPopup().Prompt().Title(Equals("Save Untitled left as")).Type("left.txt").Confirm()
		// The file that the left side was just saved to is its own now.
		t.ExpectPopup().Prompt().Title(Equals("Save Untitled right as")).Type("left.txt").Confirm()
		t.ExpectToast(Contains("That is the file of the other side"))
		t.ExpectPopup().Prompt().Title(Equals("Save Untitled right as")).
			Clear().
			Type(filepath.Join(absolute, "right.txt")).
			Confirm()
		t.Views().Status().IsFocused()
		t.FileSystem().FileContent("left.txt", Equals("old"))
		t.FileSystem().FileContent("right.txt", Equals("new"))

		openScratch(t)
		t.Views().DiffEditor().Content(DoesNotContain("old").DoesNotContain("new"))
		typeInEditor(t, "q")
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().PressEscape()
		unsaved("Untitled right", "Discard")
		t.Views().Status().IsFocused()
		t.Views().Files().IsVisible()
	},
})

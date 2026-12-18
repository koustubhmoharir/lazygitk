package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var UnsavedEditDiscardOpensBlame = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a row of a built-in diff with unsaved edits asks first; Discard drops the edit, opens the blame, and leaves the file as it was on disk",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shared.SetupBlameHistory(shell)
		// A second unstaged row, which stays in the diff when the removed one is taken.
		shell.UpdateFile("notes.txt", shared.BlameNotesWith("five unstaged", "working fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		saved := shared.BlameNotesWith("five unstaged", "working fifteen")
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			PressEnter()
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("- line 15")).
			Press(config.Keybinding{"x"})
		t.Views().Main().Content(DoesNotContain("- line 15"))

		t.Views().Main().
			NavigateToLine(Contains("- bob changed five")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.ExpectPopup().Menu().
			Title(Contains("Unsaved changes")).
			Select(Contains("Discard")).
			Confirm()

		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: notes.txt (")).
			SelectedLine(Contains("bob changed five"))
		t.FileSystem().FileContent("notes.txt", Equals(saved))
	},
})

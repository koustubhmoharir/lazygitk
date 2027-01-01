package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Unstaged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Staging a couple files, going in the unstaged files menu, with a line of one of them staged already, and committing",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// The first line is staged, the second is left unstaged.
		shell.CreateFileAndAdd("myfile", "myfile content\n")
		shell.UpdateFile("myfile", "myfile content\nwith a second line")
		shell.CreateFile("myfile2", "myfile2 content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			IsEmpty()

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Contains("myfile"),
				Contains("myfile2"),
			).
			SelectNextItem().
			Press(keys.Universal.FocusMainView)

		// The built-in view shows Staged ↔ Working, what is not staged: the second line only. Ctrl+PageDown
		// moves there from Committed ↔ Working by way of Committed ↔ Staged.
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<c-pgdown>"}).
			Press(config.Keybinding{"<c-pgdown>"}).
			Content(DoesNotContain("+ myfile content")).
			SelectedLine(Contains("+ with a second line")).
			Press(keys.Files.CommitChanges)

		commitMessage := "my commit message"
		t.ExpectPopup().CommitMessagePanel().Type(commitMessage).Confirm()

		t.Views().Commits().
			Lines(
				Contains(commitMessage),
			)

		// After the commit, the second line is still the file's only unstaged change.
		t.Views().Main().
			IsFocused().
			Content(Contains("+ with a second line")).
			Content(DoesNotContain("+ myfile content"))
	},
})

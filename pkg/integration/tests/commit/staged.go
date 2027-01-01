package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Staged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Staging a couple files, going in the staged files menu, with a line left unstaged, then committing",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// The second line is staged, the first is left unstaged.
		shell.CreateFileAndAdd("myfile", "with a second line\n")
		shell.UpdateFile("myfile", "myfile content\nwith a second line\n")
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

		// The built-in view shows the file as Committed ↔ Working, with both changes. Ctrl+PageDown shows
		// Committed ↔ Staged, which has only the second line: the first is left unstaged.
		t.Views().Main().
			IsFocused().
			Content(Contains("+ myfile content")).
			Content(Contains("+ with a second line")).
			Press(config.Keybinding{"<c-pgdown>"}).
			Content(DoesNotContain("+ myfile content")).
			Content(Contains("+ with a second line")).
			Press(keys.Files.CommitChanges)

		commitMessage := "my commit message"
		t.ExpectPopup().CommitMessagePanel().Type(commitMessage).Confirm()

		t.Views().Commits().
			Lines(
				Contains(commitMessage),
			)

		// The unstaged first line is still a change of the file, and the commit has only the second line.
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<c-pgup>"}).
			Content(Contains("+ myfile content")).
			Content(DoesNotContain("+ with a second line"))
	},
})

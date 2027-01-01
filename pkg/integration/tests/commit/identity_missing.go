package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var IdentityMissing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A commit that Git refuses for want of a name and email opens the name and email menu, keeps the message, and commits once they are set",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("commit")
		shell.CreateFileAndAdd("file", "content")
		// An empty name is refused by Git, whatever the global config says.
		shell.SetConfig("user.name", "")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			Type("my message").
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Name and email")).
			Content(Contains("Git can't commit, because no name or email is set.").
				Contains("No name is set.").
				Contains("Email: CI@example.com, from ")).
			Select(Contains("Only this repository")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Name:")).
			InitialText(Equals("")).
			Type("Ann").
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Email:")).
			InitialText(Equals("CI@example.com")).
			Clear().
			Type("ann@example.com").
			Confirm()

		t.ExpectToast(Equals("Commits here are now by Ann <ann@example.com>"))

		t.Views().Files().
			Press(keys.Files.CommitChanges)

		t.ExpectPopup().CommitMessagePanel().
			Content(Equals("my message")).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("my message"),
				Contains("commit"),
			)
	},
})

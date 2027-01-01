package remote

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var EditUrl = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Edit the URL of a remote: switch it between SSH and HTTPS, and set and remove its push URL",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("commit")
		shell.RunCommand([]string{"git", "remote", "add", "origin", "https://github.com/owner/repo.git"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Remotes().
			Focus().
			Lines(
				Contains("origin").IsSelected(),
			).
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit origin")).
			Select(Contains("Use SSH: git@github.com:owner/repo.git")).
			Confirm()

		t.FileSystem().FileContent(".git/config", Contains("url = git@github.com:owner/repo.git"))

		t.Views().Remotes().
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit origin")).
			Select(Contains("Use HTTPS: https://github.com/owner/repo.git")).
			Confirm()

		t.FileSystem().FileContent(".git/config", Contains("url = https://github.com/owner/repo.git"))

		t.Views().Remotes().
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit origin")).
			Select(Contains("Set a separate push URL")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("Push URL of origin:")).
			InitialText(Equals("https://github.com/owner/repo.git")).
			Clear().
			Type("git@example.com:owner/push.git").
			Confirm()

		t.FileSystem().FileContent(".git/config", Contains("pushurl = git@example.com:owner/push.git"))

		t.Views().Remotes().
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit origin")).
			Select(Contains("Change the push URL: git@example.com:owner/push.git"))

		t.Views().Menu().
			Press(config.Keybinding{"d"})

		t.FileSystem().FileContent(".git/config", DoesNotContain("pushurl"))
	},
})

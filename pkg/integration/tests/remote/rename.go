package remote

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Rename = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Rename a remote from its F2 menu; the renamed remote stays selected even when the list re-sorts",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("commit")
		shell.RunCommand([]string{"git", "remote", "add", "alpha", "https://example.com/alpha.git"})
		shell.RunCommand([]string{"git", "remote", "add", "origin", "https://github.com/owner/repo.git"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Remotes().
			Focus().
			Lines(
				Contains("origin").IsSelected(),
				Contains("alpha"),
			).
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit origin")).
			Select(Contains("Rename")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("New name of origin:")).
			InitialText(Equals("origin")).
			Clear().
			Type("zeta").
			Confirm()

		// origin sorts first, so the renamed remote moves to the bottom and must stay selected.
		t.Views().Remotes().
			Lines(
				Contains("alpha"),
				Contains("zeta").IsSelected(),
			)

		t.FileSystem().FileContent(".git/config", Contains(`[remote "zeta"]`))
		t.FileSystem().FileContent(".git/config", DoesNotContain(`[remote "origin"]`))
	},
})

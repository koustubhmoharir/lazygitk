package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendAtConflictUnderPathFilter = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amend in Files at a conflict stop asks what to do, even when a path filter hides the rebase's commits",
	ExtraCmdArgs: []string{"-f=file"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "base\n")
		shell.Commit("base")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file", "feature\n")
		shell.Commit("feature change")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file", "master\n")
		shell.Commit("master change")
		shell.Checkout("feature")
		shell.RunCommandExpectError([]string{"git", "rebase", "master"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Files.AmendLastCommit)
		t.ExpectToast(Equals("Disabled: Some files still have conflicts. Resolve and stage them before you amend."))

		t.Shell().UpdateFileAndAdd("file", "resolved\n")
		t.Views().Files().
			Press(keys.Files.RefreshFiles).
			Lines(Contains("M  file")).
			Press(keys.Files.AmendLastCommit)

		t.ExpectPopup().Menu().
			Title(Equals("Amend commit")).
			Select(Contains("Continue the rebase")).
			Cancel()
	},
})

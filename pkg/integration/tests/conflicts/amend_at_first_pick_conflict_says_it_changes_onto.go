package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendAtFirstPickConflictSaysItChangesOnto = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amend at a conflict of the first commit of a rebase says that it changes a commit outside the rebase",
	ExtraCmdArgs: []string{},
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
		shell.UpdateFileAndAdd("file", "resolved\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Files.AmendLastCommit)

		t.ExpectPopup().Menu().
			Title(Equals("Amend commit")).
			Content(Contains(`stopped at a conflict in `).Contains(`"feature change".`)).
			Content(Contains(`squash it into`)).
			Content(Contains(`which is not one of the commits`)).
			Cancel()
	},
})

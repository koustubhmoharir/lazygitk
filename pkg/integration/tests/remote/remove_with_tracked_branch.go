package remote

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RemoveWithTrackedBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Remove a remote that a local branch tracks: the question says the branch loses its tracking branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CloneIntoRemote("origin")
		shell.PushBranchAndSetUpstream("origin", "master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Remotes().
			Focus().
			Lines(
				Contains("origin"),
			).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Confirmation().
			Title(Equals("Remove the remote origin?")).
			Content(Contains("Its remote-tracking branches will be removed here. Nothing changes on the remote. 1 branch will lose its tracking branch.")).
			Confirm()

		t.Views().Remotes().
			IsEmpty()
	},
})

package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendPushedCommitWarnsForcePush = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amend asks about a commit that is already on the remote branch, and says that a force push will be needed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("file", "base\n").
			Commit("pushed commit").
			CloneIntoRemote("origin").
			PushBranchAndSetUpstream("origin", "master").
			UpdateFileAndAdd("file", "changed\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Files.AmendLastCommit)

		t.ExpectPopup().Confirmation().
			Title(Equals("Amend last commit")).
			Content(Contains(`Amend `).Contains(`"pushed commit" with the staged changes?`).
				Contains("It is already on origin/master, so you will have to force push.")).
			Cancel()
	},
})

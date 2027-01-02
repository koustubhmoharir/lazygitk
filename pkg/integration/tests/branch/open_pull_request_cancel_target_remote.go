package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var OpenPullRequestCancelTargetRemote = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Cancel selection of a pull request target remote",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// Create an initial commit ('git branch set-upstream-to' bails out otherwise)
		shell.CreateFileAndAdd("file", "content1")
		shell.Commit("one")

		// Create a new branch
		shell.NewBranch("branch-1")

		// Create a couple of remotes
		shell.CloneIntoRemote("upstream")
		shell.CloneIntoRemote("origin")

		// To allow a pull request to be created from a branch, it must have an upstream set.
		shell.SetBranchUpstream("branch-1", "origin/branch-1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Open a PR for the current branch (i.e. 'branch-1')
		t.Views().
			Branches().
			Focus().
			Press(keys.Branches.ViewPullRequestOptions)

		t.ExpectPopup().
			Menu().
			Title(Equals("Create a pull request")).
			Select(Contains("another branch…")).
			Confirm()

		// The picker offers configured remotes and can be cancelled.
		t.ExpectPopup().Menu().
			Title(Equals("Which remote has the target branch?")).
			Content(Contains("origin").Contains("upstream")).
			Cancel()
	},
})

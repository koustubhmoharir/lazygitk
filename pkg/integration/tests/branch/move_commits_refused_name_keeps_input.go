package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveCommitsRefusedNameKeepsInput = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move commits to a new branch whose name already exists: the name prompt opens again with the typed name and a valid name then moves the commits",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CloneIntoRemote("origin")
		shell.PushBranchAndSetUpstream("origin", "master")
		shell.NewBranch("feature")
		shell.EmptyCommit("feature branch commit")
		shell.PushBranchAndSetUpstream("origin", "feature")
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.Commit("new commit 1")
		shell.EmptyCommit("new commit 2")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("feature ↑2").IsSelected(),
				Contains("master ✓"),
			).
			Press(keys.Branches.MoveCommitsToNewBranch)

		t.ExpectPopup().Menu().
			Title(Equals("Move commits to new branch")).
			Select(Contains("From origin/master (cherry-picks the commits)")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("New branch name:")).
			Type("feature").
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("New branch name:")).
			InitialText(Equals("feature"))
		t.ExpectToast(Equals("A branch named feature already exists."))
		t.ExpectPopup().Prompt().
			Title(Equals("New branch name:")).
			InitialText(Equals("feature")).
			Clear().
			Type("new branch").
			Confirm()

		t.Views().Branches().
			Lines(
				Contains("new-branch").DoesNotContain("↑").IsSelected(),
				Contains("feature ✓"),
				Contains("master ✓"),
			)
	},
})

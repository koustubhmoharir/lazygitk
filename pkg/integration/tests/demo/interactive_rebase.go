package demo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var InteractiveRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Interactive rebase",
	ExtraCmdArgs: []string{"log", "--screen-mode=full"},
	Skip:         false,
	IsDemo:       true,
	SetupConfig: func(config *config.AppConfig) {
		setDefaultDemoConfig(config)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateRepoHistory()

		shell.NewBranch("feature/demo")

		shell.CreateNCommitsWithRandomMessages(10)

		shell.CloneIntoRemote("origin")

		shell.SetBranchUpstream("feature/demo", "origin/feature/demo")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.SetCaptionPrefix("Interactive rebase")
		t.Wait(1000)

		t.Views().Commits().
			IsFocused().
			Press(keys.Commits.StartInteractiveRebase)

		// The menu offers the branch's base or the selected commit; the branch's base is the first item.
		t.ExpectPopup().Menu().
			Title(Equals("Start interactive rebase")).
			Select(Contains("All commits of the branch")).
			Confirm()

		t.Views().Commits().
			SetCaptionPrefix("Move commits in the rebase").
			PressFast(keys.Universal.RangeSelectDown).
			PressFast(keys.Universal.RangeSelectDown).
			PressFast(keys.Commits.MoveDownCommit).
			PressFast(keys.Commits.MoveDownCommit).
			Delay().
			SetCaptionPrefix("Drop a commit").
			SelectNextItem().
			SelectNextItem().
			Press(keys.Universal.Remove).
			SetCaptionPrefix("Edit a commit").
			SelectNextItem().
			Press(keys.Universal.Edit).
			SetCaptionPrefix("Continue the rebase").
			Press(keys.Universal.CreateRebaseOptionsMenu).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Contains("Rebase options")).
					Select(Contains("continue")).
					Confirm()
			}).
			// The edit stops the rebase, so continue once more to finish it.
			Press(keys.Universal.CreateRebaseOptionsMenu).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Contains("Rebase options")).
					Select(Contains("continue")).
					Confirm()
			}).
			SetCaptionPrefix("Push to remote").
			Press(keys.Universal.NextScreenMode).
			Press(keys.Universal.Push).
			Tap(func() {
				sourceOID := t.Git().GetCommitHash("refs/heads/feature/demo")
				leaseOID := t.Git().GetCommitHash("refs/remotes/origin/feature/demo")
				t.ReviewBranchForcePush("feature/demo", "feature/demo", sourceOID, "refs/remotes/origin/feature/demo", leaseOID).
					Select(Contains("Push with reviewed lease")).Confirm()
			})
	},
})

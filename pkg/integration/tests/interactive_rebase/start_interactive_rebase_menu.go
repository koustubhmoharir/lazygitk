package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StartInteractiveRebaseMenu = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The g i menu starts an interactive rebase from the branch's base or from the selected commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("main")
		shell.EmptyCommit("initial commit")
		shell.EmptyCommit("last main commit")

		shell.NewBranch("feature-branch")
		shell.EmptyCommit("feature one")
		shell.EmptyCommit("feature two")
		shell.EmptyCommit("feature three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("feature three").IsSelected(),
				Contains("feature two"),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			NavigateToLine(Contains("feature two")).
			Press(keys.Commits.StartInteractiveRebase)

		// Both items show how many commits the rebase replays after its pause.
		t.ExpectPopup().Menu().
			Title(Equals("Start interactive rebase")).
			Lines(
				Contains("All commits of the branch (3 commits to replay)"),
				Contains("From the selected commit (1 commit to replay)"),
				Contains("Cancel"),
			).
			Cancel()

		// Escape leaves the commits alone, and no rebase starts.
		t.Views().Commits().
			Lines(
				Contains("feature three"),
				Contains("feature two").IsSelected(),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			)

		t.Common().StartInteractiveRebaseForBranch()

		// The selection stays on the commit it was on, which is now a pending todo.
		t.Views().Commits().
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("feature three"),
				Contains("feature two").IsSelected(),
				Contains("feature one"),
				Contains("─── Commits"),
				Contains("last main commit"),
				Contains("initial commit"),
			)

		t.Common().AbortRebase()

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("feature two"))

		t.Common().StartInteractiveRebaseFromSelection()

		// The rebase pauses at the selected commit, and only the commits above it are pending.
		t.Views().Commits().
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("feature three"),
				Contains("─── Commits"),
				Contains("feature two").IsSelected(),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			)

		t.Common().AbortRebase()
	},
})

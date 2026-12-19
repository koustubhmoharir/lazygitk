package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveAcrossBranchBoundaryInRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move a commit across a branch boundary in a stack of branches, in an interactive rebase of the whole stack",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.38.0"),
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.MainBranches = []string{"master"}
		config.GetUserConfig().Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(1).
			NewBranch("branch1").
			CreateNCommitsStartingAt(2, 2).
			NewBranch("branch2").
			CreateNCommitsStartingAt(2, 4)

		shell.SetConfig("rebase.updateRefs", "true")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("CI commit-05").IsSelected(),
				Contains("CI commit-04"),
				Contains("CI * commit-03"),
				Contains("CI commit-02"),
				Contains("CI commit-01"),
			).
			NavigateToLine(Contains("commit-01")).
			Tap(func() {
				t.Common().StartInteractiveRebaseFromSelection()
			}).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("CI commit-05"),
				Contains("pick").Contains("CI commit-04"),
				Contains("update-ref").Contains("branch1"),
				Contains("pick").Contains("CI commit-03"),
				Contains("pick").Contains("CI commit-02"),
				Contains("update-ref").Contains("master"),
				Contains("─── Commits"),
				Contains("CI commit-01"),
			).
			NavigateToLine(Contains("commit-04")).
			Press(keys.Commits.MoveDownCommit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("CI commit-05"),
				Contains("update-ref").Contains("branch1"),
				Contains("pick").Contains("CI commit-04").IsSelected(),
				Contains("pick").Contains("CI commit-03"),
				Contains("pick").Contains("CI commit-02"),
				Contains("update-ref").Contains("master"),
				Contains("─── Commits"),
				Contains("CI commit-01"),
			).
			// The second move takes commit-04 past commit-03 too, so branch1 stays on commit-03
			Press(keys.Commits.MoveDownCommit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("CI commit-05"),
				Contains("update-ref").Contains("branch1"),
				Contains("pick").Contains("CI commit-03"),
				Contains("pick").Contains("CI commit-04").IsSelected(),
				Contains("pick").Contains("CI commit-02"),
				Contains("update-ref").Contains("master"),
				Contains("─── Commits"),
				Contains("CI commit-01"),
			).
			Tap(func() {
				t.Common().ContinueRebase()
			}).
			// The selection is not asserted here: after the continue it is not on commit-04.
			Lines(
				Contains("CI commit-05"),
				Contains("CI * commit-03"),
				Contains("CI commit-04"),
				Contains("CI commit-02"),
				Contains("CI commit-01"),
			)
	},
})

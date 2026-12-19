package cherry_pick

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CherryPickWithFilterOn = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "c p works with a log filter on: the review names no hidden commit, the pick runs, and the filter stays on",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("base.txt", "base\n").Commit("base").
			NewBranch("feature").
			CreateFileAndAdd("feature.txt", "feature\n").Commit("feature commit").
			Checkout("master").
			CreateFileAndAdd("m1.txt", "m1\n").Commit("m1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		masterOID := t.Git().GetCommitHash("master")
		featureOID := t.Git().GetCommitHash("feature")

		// A path filter on feature.txt shows only the feature commit, which is on another branch.
		commits := t.Views().Commits().Focus()
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("Enter path:")).Type("feature.txt").Confirm()
		commits.Lines(Contains("feature commit"))

		// The review names the picked commit and does not say it is hidden: the view shows it.
		t.Common().CherryPickSelectionWithDefaultKeys(commits)
		t.ExpectPopup().Alert().
			Title(Equals("Cherry-pick")).
			Content(Contains("Current destination: refs/heads/master at " + masterOID + "\n\nCherry-pick these commits in this order:\n" +
				CherryPickReviewRow(1, featureOID, "feature commit")).
				DoesNotContain("not in the current view")).
			Confirm()

		// The pick runs with the filter on, and the filter stays on.
		t.Views().Information().Content(Contains("Filtering by 'feature.txt'"))
		commits.Lines(
			Contains("feature commit"),
			Contains("feature commit"),
		)
		t.Git().SameCommitAs("master^", masterOID)
	},
})

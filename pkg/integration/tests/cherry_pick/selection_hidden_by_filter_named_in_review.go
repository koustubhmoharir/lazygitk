package cherry_pick

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectionHiddenByFilterNamedInReview = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "c p with a selected commit that a path filter hides names it in the review as not in the current view; cancelling changes nothing",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("base.txt", "base\n").Commit("base").
			NewBranch("source").
			CreateFileAndAdd("s1.txt", "s1\n").Commit("s1").
			CreateFileAndAdd("s2.txt", "s2\n").Commit("s2").
			Checkout("master").
			CreateFileAndAdd("m1.txt", "m1\n").Commit("m1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		masterOID := t.Git().GetCommitHash("master")
		s1OID := t.Git().GetCommitHash("source~1")
		s2OID := t.Git().GetCommitHash("source")

		commits := t.Views().Commits().Focus()
		space := config.Keybinding{"<space>"}
		commits.NavigateToLine(Contains("s1")).Press(space)
		commits.NavigateToLine(Contains("s2")).Press(space)
		commits.ExplicitSelection(Contains("s2"), Contains("s1"))

		// A path filter on s1.txt hides s2, which stays in the selection.
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("Enter path:")).Type("s1.txt").Confirm()
		commits.Lines(Contains("s1"))
		commits.Subtitle(Equals("2 selected, 1 not shown"))

		// The review names s2 as not in the current view, and counts it on a line above the list.
		commits.Press(config.Keybinding{"c"})
		t.ExpectPopup().Menu().Title(Equals("c"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Cherry-pick")).
			Content(Contains("1 of these commits is not in the current view.\n\n" +
				"Current destination: refs/heads/master at " + masterOID + "\n\n" +
				"Cherry-pick these commits in this order:\n" +
				CherryPickReviewRow(1, s1OID, "s1") + "\n" +
				CherryPickReviewRow(2, s2OID, "s2") + " (not in the current view)")).
			Cancel()

		// Cancel changes nothing: nothing was picked, and the selection and filter are as they were.
		t.Git().SameCommitAs("master", masterOID)
		commits.Subtitle(Equals("2 selected, 1 not shown"))
		commits.Lines(Contains("s1"))
		t.Views().Information().Content(Contains("Filtering by 's1.txt'"))
	},
})

package cherry_pick

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var NoCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Cherry-pick commits without committing: the changes are staged, and the selection is cleared",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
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

		// c n is c p without committing: the review says so, and the list is the same.
		commits.Press(config.Keybinding{"c"})
		t.ExpectPopup().Menu().Title(Equals("c"))
		t.Views().Menu().Press(config.Keybinding{"n"})
		t.ExpectPopup().Alert().
			Title(Equals("Cherry-pick without committing")).
			Content(Contains(fmt.Sprintf("Current destination: refs/heads/master at %s\n\nCherry-pick these commits in this order:\n%s\n%s\n\nThe changes will be staged, not committed.",
				masterOID,
				CherryPickReviewRow(1, s1OID, "s1"),
				CherryPickReviewRow(2, s2OID, "s2")))).
			Confirm()

		t.ExpectToast(Equals("The changes are staged"))

		// No commit is made, and Files has the focus with the staged files.
		commits.TopLines(Contains("m1"))
		t.Views().Files().
			IsFocused().
			ContainsLines(
				Contains("s1.txt"),
				Contains("s2.txt"),
			)
		t.Views().Status().Content(DoesNotContain("cherry-picking"))
		commits.ExplicitSelection()
	},
})

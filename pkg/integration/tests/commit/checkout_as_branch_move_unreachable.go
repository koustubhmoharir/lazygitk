package commit

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CheckoutAsBranchMoveUnreachable = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Moving a branch to an older commit says in full how many of its commits would become unreachable",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("base.txt", "base\n").
			Commit("commit-01").
			NewBranch("topic").
			CreateFileAndAdd("a.txt", "a\n").
			Commit("commit-02").
			CreateFileAndAdd("b.txt", "b\n").
			Commit("commit-03").
			Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		commits := t.Views().Commits()
		oldTip := t.Git().GetCommitHash("topic")
		target := t.Git().GetCommitHash("master")

		commits.Focus().NavigateToLine(Contains("commit-01"))
		commits.Press(keys.Commits.CheckoutCommit)
		t.ExpectPopup().Menu().
			Title(Equals("Checkout branch or commit")).
			Select(Contains("Checkout as branch")).
			Confirm()
		t.ExpectPopup().Prompt().
			Title(Equals("Check out " + target[:8] + " as branch:")).
			Type("topic").
			Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Move branch and check out")).
			Content(Equals(fmt.Sprintf(
				"Move topic to %s \"commit-01\" and check it out?\n\ntopic is currently at %s \"commit-03\". 2 of its commits would become unreachable from any branch.",
				target[:8], oldTip[:8]))).
			Cancel()

		t.Git().CurrentBranchName("master")
		if got := t.Git().GetCommitHash("topic"); got != oldTip {
			t.Fail("Cancelling the move changed topic to " + got)
		}
	},
})

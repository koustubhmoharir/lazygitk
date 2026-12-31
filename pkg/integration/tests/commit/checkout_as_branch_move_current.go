package commit

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CheckoutAsBranchMoveCurrent = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Checking out an older commit under the name of the current branch asks in full, and says what its move leaves unreachable",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("base.txt", "base\n").
			Commit("commit-01").
			CreateFileAndAdd("a.txt", "a\n").
			Commit("commit-02").
			CreateFileAndAdd("b.txt", "b\n").
			Commit("commit-03")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		commits := t.Views().Commits()
		oldTip := t.Git().GetCommitHash("master")
		target := t.Git().GetCommitHash("HEAD~2")

		commits.Focus().NavigateToLine(Contains("commit-01"))
		commits.Press(keys.Commits.CheckoutCommit)
		t.ExpectPopup().Menu().
			Title(Equals("Checkout branch or commit")).
			Select(Contains("Checkout as branch")).
			Confirm()
		t.ExpectPopup().Prompt().
			Title(Equals("Check out " + target[:8] + " as branch:")).
			Type("master").
			Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Move branch and check out")).
			Content(Equals(fmt.Sprintf(
				"Move master, the current branch, to %s \"commit-01\"?\n\nmaster is currently at %s \"commit-03\". 2 of its commits would become unreachable from any branch.\n\nThe working tree will be updated to match.",
				target[:8], oldTip[:8]))).
			Cancel()

		t.Git().CurrentBranchName("master")
		if got := t.Git().GetCommitHash("master"); got != oldTip {
			t.Fail("Cancelling the move changed master to " + got)
		}
	},
})

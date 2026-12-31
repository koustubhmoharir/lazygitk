package branch

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PlaceAtCommitMoveUnreachable = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Moving a branch with create or move says in full what the move leaves unreachable, and that the current branch stays",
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
		commits.Press(keys.Universal.OptionMenu)
		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Filter("Create/move branch here").Confirm()
		t.ExpectPopup().Prompt().Title(Contains("Create or move a branch to")).Type("topic").Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Move branch")).
			Content(Equals(fmt.Sprintf(
				"Move topic to %s \"commit-01\"?\n\ntopic is currently at %s \"commit-03\". 2 of its commits would become unreachable from any branch.\n\nThe current branch and working tree will not change.",
				target[:8], oldTip[:8]))).
			Cancel()

		t.Git().CurrentBranchName("master")
		if got := t.Git().GetCommitHash("topic"); got != oldTip {
			t.Fail("Cancelling the move changed topic to " + got)
		}
	},
})

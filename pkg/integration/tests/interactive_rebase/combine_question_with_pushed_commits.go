package interactive_rebase

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

var CombineQuestionWithPushedCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "g c asks to combine the selected commits, says that one other commit is rebased, and says the rebased commits are already on the tracking branch; Cancel changes nothing",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(4).
			RunCommand([]string{"git", "remote", "add", "origin", "."}).
			RunCommand([]string{"git", "config", "branch.master.remote", "origin"}).
			RunCommand([]string{"git", "config", "branch.master.merge", "refs/heads/master"}).
			RunCommand([]string{"git", "update-ref", "refs/remotes/origin/master", "HEAD"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		head := t.Git().GetCommitHash("HEAD")
		two := t.Git().GetCommitHash("HEAD~2")
		three := t.Git().GetCommitHash("HEAD~1")
		space := config.Keybinding{"<space>"}
		commits := t.Views().Commits().Focus()
		commits.NavigateToLine(Contains("commit-02")).Press(space)
		commits.NavigateToLine(Contains("commit-03")).Press(space)
		commits.Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"c"})

		t.ExpectPopup().Confirmation().
			Title(Equals("Combine commits")).
			Content(Equals(fmt.Sprintf(
				"Combine 2 commits into one?\n\n1. %s commit-02\n2. %s commit-03\n\n"+
					"The combined commit will take the place of the oldest one. 1 other commit will be rebased. "+
					"These commits are already on origin/master, so you will have to force push.",
				utils.ShortHash(two), utils.ShortHash(three)))).
			Cancel()

		if got := t.Git().GetCommitHash("HEAD"); got != head {
			t.Fail("Cancelling the combine review moved HEAD")
		}
	},
})

package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// Fork: both squash choices are disabled while files are staged, because the
// squash would commit them with its result. The menu stays open.
var SquashMergeStagedChangesDisableSquash = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Squash choices of the merge menu are disabled while files are staged",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("original-branch").
			EmptyCommit("one").
			NewBranch("change-branch").
			CreateFileAndAdd("work", "content").
			Commit("work").
			Checkout("original-branch").
			CreateFileAndAdd("staged", "keep\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().Focus().NavigateToLine(Contains("change-branch")).Press(keys.Branches.MergeIntoCurrentBranch)

		reason := "Disabled: Can't squash: there are staged changes. Commit or unstage them first."
		t.ExpectPopup().Menu().Title(Equals("Merge")).
			Select(MatchesRegexp(`^[[:space:]]*u → Squash merge and leave uncommitted`)).Confirm()
		t.ExpectToast(Equals(reason))
		t.ExpectPopup().Menu().Title(Equals("Merge")).
			Select(MatchesRegexp(`^[[:space:]]*s → Squash merge and commit`)).Confirm()
		t.ExpectToast(Equals(reason))
		t.ExpectPopup().Menu().Title(Equals("Merge")).Cancel()
		t.Views().Files().Lines(Contains("staged"))
	},
})

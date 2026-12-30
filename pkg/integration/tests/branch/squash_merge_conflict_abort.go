package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// Fork: a squash that stopped at conflicts is aborted from the conflict menu.
// Git's merge --abort does not apply to a squash, so the abort restores the
// files and removes SQUASH_MSG instead.
var SquashMergeConflictAbort = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A squash that stopped at conflicts is aborted from the conflict menu",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("original-branch").
			CreateFileAndAdd("file", "base\n").
			Commit("base").
			NewBranch("topic").
			UpdateFileAndAdd("file", "topic\n").
			Commit("topic change").
			Checkout("original-branch").
			UpdateFileAndAdd("file", "main\n").
			Commit("main change")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		mainOID := t.Git().GetCommitHash("HEAD")

		t.Views().Branches().Focus().NavigateToLine(Contains("topic")).Press(keys.Branches.MergeIntoCurrentBranch)
		t.ExpectPopup().Menu().Title(Equals("Merge")).
			Select(MatchesRegexp(`^[[:space:]]*u → Squash merge and leave uncommitted`)).Confirm()

		t.ExpectPopup().Menu().Title(Equals("Conflicts!")).
			ContainsLines(Contains("View conflicts"), Contains("Abort the squash merge")).
			Select(Contains("Abort the squash merge")).Confirm()

		t.FileSystem().FileContent("file", Equals("main\n"))
		t.FileSystem().PathNotPresent(".git/SQUASH_MSG")
		t.Views().Status().Content(DoesNotContain("merging"))
		if got := t.Git().GetCommitHash("HEAD"); got != mainOID {
			t.Fail("the abort moved HEAD")
		}
	},
})

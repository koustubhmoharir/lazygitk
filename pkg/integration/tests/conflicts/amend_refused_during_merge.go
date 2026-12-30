package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendRefusedDuringMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amend in Files says why it can't amend while a merge has conflicts, and changes nothing",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "base\n")
		shell.Commit("base")
		shell.NewBranch("feature")
		shell.UpdateFileAndAdd("file", "feature\n")
		shell.Commit("feature change")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("file", "master\n")
		shell.Commit("master change")
		shell.RunCommandExpectError([]string{"git", "merge", "feature"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		headBefore := t.Git().GetCommitHash("HEAD")

		t.Views().Files().
			Focus().
			Press(keys.Files.AmendLastCommit)

		t.ExpectToast(Equals("Disabled: A commit can't be amended during a merge. Continue or abort the merge first."))
		t.Views().Menu().IsInvisible()
		if got := t.Git().GetCommitHash("HEAD"); got != headBefore {
			t.Fail("Amend during a merge moved HEAD to " + got)
		}
	},
})

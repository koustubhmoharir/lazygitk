package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PushSubmoduleCommitsBlocked = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Submodule commits on no branch cannot be pushed, so neither can the parent",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupUnpushedSubmoduleCommit(shell)
		// Leave the recorded commit on a detached HEAD only.
		shell.RunCommand([]string{"git", "-C", "sub", "checkout", "--detach"})
		shell.RunCommand([]string{"git", "-C", "sub", "branch", "-f", "master", "origin/master"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().Focus().NavigateToLine(Contains("master")).Press(keys.Universal.Push)
		t.ExpectPopup().Menu().
			Title(Equals("Push selected branch")).
			Select(Contains("Push this branch")).
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Submodule commits not pushed")).
			Content(Contains("sub: 1 commit, no branch to push"))
		// The crossed-out push is not the default.
		t.Views().Menu().SelectedLine(Contains("Enter sub"))
		t.ExpectPopup().Menu().
			Title(Equals("Submodule commits not pushed")).
			Select(Contains("Push submodules, then master")).
			Confirm()
		t.ExpectToast(Contains("sub: no branch to push"))
		t.ExpectPopup().Menu().Title(Equals("Submodule commits not pushed")).Cancel()
		t.ExpectPopup().Menu().Title(Equals("Push selected branch")).Cancel()

		t.Shell().RunShellCommand("git --git-dir=../sub_remote log -1 --format=%s master > .git/assert-sub-remote")
		t.FileSystem().FileContent(".git/assert-sub-remote", Equals("sub base\n"))
		t.Shell().RunShellCommand("git --git-dir=../origin log -1 --format=%s master > .git/assert-origin")
		t.FileSystem().FileContent(".git/assert-origin", Equals("add submodule\n"))
	},
})

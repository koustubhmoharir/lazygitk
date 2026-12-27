package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PushSubmoduleCommitsFirst = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pushing a branch that needs unpushed submodule commits offers to push the submodule first",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupUnpushedSubmoduleCommit(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().Focus().NavigateToLine(Contains("master")).Press(keys.Universal.Push)
		t.ExpectPopup().Menu().
			Title(Equals("Push selected branch")).
			Select(Contains("Push this branch")).
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Submodule commits not pushed")).
			Content(Contains("sub: 1 commit on master to origin/master")).
			Select(Contains("Push submodules, then master")).
			Confirm()

		t.Shell().RunShellCommand("git --git-dir=../sub_remote log -1 --format=%s master > .git/assert-sub-remote")
		t.FileSystem().FileContent(".git/assert-sub-remote", Equals("sub change\n"))
		t.Shell().RunShellCommand("git --git-dir=../origin log -1 --format=%s master > .git/assert-origin")
		t.FileSystem().FileContent(".git/assert-origin", Equals("record sub change\n"))
	},
})

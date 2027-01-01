package remote

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Prune = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Prune the remote-tracking branches that origin no longer has, with g p in Remotes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("commit")
		shell.NewBranch("feature/a")
		shell.EmptyCommit("on feature a")
		shell.RunCommand([]string{"git", "checkout", "master"})
		shell.CloneIntoRemote("origin")
		// origin deletes its branch; the local remote-tracking branch is left behind
		shell.RunCommand([]string{"git", "--git-dir=../origin", "update-ref", "-d", "refs/heads/feature/a"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Remotes().
			Focus().
			Lines(
				Contains("origin").IsSelected(),
			).
			Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"p"})

		t.ExpectPopup().Confirmation().
			Title(Equals("Prune origin")).
			Content(Contains("Remove 1 remote-tracking branch that no longer exists on origin?").
				Contains("origin/feature/a")).
			Confirm()

		t.ExpectToast(Equals("Removed 1 remote-tracking branch of origin"))

		t.Shell().RunShellCommand("test -z \"$(git for-each-ref refs/remotes/origin/feature/a)\"")
		t.Shell().RunShellCommand("test -n \"$(git for-each-ref refs/heads/feature/a)\"")
	},
})

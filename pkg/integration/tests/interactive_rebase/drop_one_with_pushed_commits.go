package interactive_rebase

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DropOneWithPushedCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Dropping a commit whose rewritten commits are on the remote branch asks in full, and says they will need a force push",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(3).
			RunCommand([]string{"git", "remote", "add", "origin", "."}).
			RunCommand([]string{"git", "config", "branch.master.remote", "origin"}).
			RunCommand([]string{"git", "config", "branch.master.merge", "refs/heads/master"}).
			RunCommand([]string{"git", "update-ref", "refs/remotes/origin/master", "HEAD"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		older := t.Git().GetCommitHash("HEAD~1")

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("commit-02")).
			Press(keys.Universal.Remove)
		t.ExpectPopup().Confirmation().
			Title(Equals("Drop commit")).
			Content(Equals(fmt.Sprintf(
				"Drop %s \"commit-02\"?\n\nThe commit after it will be rebased. These commits are already on origin/master, so you will have to force push.",
				older[:8]))).
			Cancel()

		t.Views().Commits().
			Lines(
				Contains("commit-03"),
				Contains("commit-02").IsSelected(),
				Contains("commit-01"),
			)
	},
})

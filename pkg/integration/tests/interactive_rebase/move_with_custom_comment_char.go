package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveWithCustomCommentChar = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Moves a todo down and back up in an interactive rebase with the 'core.commentChar' option set to a custom character",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("core.commentChar", ";")
		shell.CreateNCommits(3)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			NavigateToLine(Contains("commit-01")).
			Tap(func() {
				t.Common().StartInteractiveRebaseFromSelection()
			}).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("─── Commits"),
				Contains("commit-01").IsSelected(),
			).
			NavigateToLine(Contains("commit-03")).
			Press(keys.Commits.MoveDownCommit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("commit-02"),
				Contains("commit-03").IsSelected(),
				Contains("─── Commits"),
				Contains("commit-01"),
			).
			Press(keys.Commits.MoveUpCommit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("commit-03").IsSelected(),
				Contains("commit-02"),
				Contains("─── Commits"),
				Contains("commit-01"),
			).
			Tap(func() {
				t.Common().ContinueRebase()
			}).
			Lines(
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01"),
			)
	},
})

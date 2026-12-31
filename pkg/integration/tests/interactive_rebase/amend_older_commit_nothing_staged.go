package interactive_rebase

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendOlderCommitNothingStaged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amending an older commit with nothing staged asks one question, which names the commit and says what the rebase does",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(2).
			CreateFile("fixup-file", "fixup content\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		older := t.Git().GetCommitHash("HEAD~1")

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("commit-01")).
			Press(keys.Commits.AmendToCommit)
		t.ExpectPopup().Confirmation().
			Title(Equals("Nothing staged")).
			Content(Equals(fmt.Sprintf(
				"Nothing is staged. Stage all changes, including untracked files, and amend %s \"commit-01\" with them?\n\nThe commit after it will be rebased.",
				older[:8]))).
			Confirm()
		t.Views().Confirmation().IsInvisible()

		t.Views().Commits().
			Lines(
				Contains("commit-02"),
				Contains("commit-01").IsSelected(),
			)
	},
})

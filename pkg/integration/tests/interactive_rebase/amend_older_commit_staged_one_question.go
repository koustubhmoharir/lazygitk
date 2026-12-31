package interactive_rebase

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendOlderCommitStagedOneQuestion = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amending staged changes into an older commit asks one question, which says what the rebase will do",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(2).
			CreateFileAndAdd("fixup-file", "fixup content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		older := t.Git().GetCommitHash("HEAD~1")

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("commit-01")).
			Press(keys.Commits.AmendToCommit)
		t.ExpectPopup().Confirmation().
			Title(Equals("Amend commit")).
			Content(Equals(fmt.Sprintf(
				"Amend %s \"commit-01\" with the staged changes?\n\nThe commit after it will be rebased.",
				older[:8]))).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("commit-02"),
				Contains("commit-01").IsSelected(),
			)
		t.Views().Main().
			Content(Contains("fixup content"))
	},
})

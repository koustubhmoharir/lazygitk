package interactive_rebase

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendFormerHeadAfterExternalCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amends the selected commit, not the new HEAD, when a commit was made outside after the list was loaded",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(2)
		shell.CreateFileAndAdd("fixup-file", "fixup content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		selected := t.Git().GetCommitHash("HEAD")
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit-02").IsSelected(),
				Contains("commit-01"),
			)

		// The commit leaves the staged file staged.
		t.Shell().RunCommand([]string{"git", "commit", "--allow-empty", "--only", "-m", "external commit"})

		t.Views().Commits().Press(keys.Commits.AmendToCommit)
		t.ExpectPopup().Confirmation().
			Title(Equals("Amend commit")).
			Content(Equals(fmt.Sprintf(
				"Amend %s \"commit-02\" with the staged changes?\n\nThe commit after it will be rebased.",
				selected[:8]))).
			Confirm()

		t.Views().Commits().
			Lines(
				Contains("external commit"),
				Contains("commit-02"),
				Contains("commit-01"),
			).
			NavigateToLine(Contains("commit-02"))
		t.Views().Main().Content(Contains("fixup content"))
	},
})

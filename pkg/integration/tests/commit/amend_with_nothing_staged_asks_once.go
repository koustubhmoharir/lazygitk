package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendWithNothingStagedAsksOnce = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amend with nothing staged asks one question, which stages everything and amends the commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "base\n")
		shell.Commit("first commit")
		shell.UpdateFile("file", "changed\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Files.AmendLastCommit)

		t.ExpectPopup().Confirmation().
			Title(Equals("Nothing staged")).
			Content(MatchesRegexp(`^Nothing is staged\. Stage all changes, including untracked files, and amend [0-9a-f]{8} "first commit" with them\?$`)).
			Confirm()

		// The one question was the only one: the amend has happened.
		t.Views().Confirmation().IsInvisible()
		t.Views().Files().IsEmpty()
		t.Views().Commits().
			Focus().
			Lines(
				Contains("first commit"),
			)
		checkCommitContainsChange(t, "first commit", "+ changed")
	},
})

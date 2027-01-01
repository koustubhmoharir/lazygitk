package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendAtRebaseConflictThenContinue = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amends at a rebase conflict, which squashes the resolution into the previous commit, and then continues the rebase",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		setupForAmendTests(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		doTheRebaseForAmendTests(t, keys)

		t.Views().Files().
			Press(keys.Files.AmendLastCommit)

		t.ExpectPopup().Menu().
			Title(Equals("Amend commit")).
			Select(MatchesRegexp(`^[[:space:]]*(?:[0-9] → )?Amend the previous commit$`)).
			Confirm()

		t.Common().ContinueRebase()

		// The conflicting commit is gone: its resolution is part of "commit two".
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit three"),
				Contains("commit two"),
				Contains("file1 changed in master"),
				Contains("base commit"),
			)

		checkCommitContainsChange(t, "commit two", "+ branch")
	},
})

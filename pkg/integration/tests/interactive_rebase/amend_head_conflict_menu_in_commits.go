package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendHeadConflictMenuInCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "While a rebase is stopped at a conflict, a on HEAD in Commits asks the same menu as a in Files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "1\n").Commit("one")
		shell.UpdateFileAndAdd("file", "1\n2\n").Commit("two")
		shell.UpdateFileAndAdd("file", "1\n2\n3\n").Commit("three")
		shell.UpdateFileAndAdd("file", "1\n2\n4\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		expectConflictMenu := func() {
			t.ExpectPopup().Menu().
				Title(Equals("Amend commit")).
				ContainsLines(
					Contains("Continue the rebase"),
					Contains("Amend the previous commit"),
				).
				Cancel()
		}

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("CI ○ two")).
			Press(keys.Commits.AmendToCommit).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Amend commit")).
					Content(Contains("with the staged changes?")).
					Confirm()
				t.Common().AcknowledgeConflicts()
			})

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file"),
			).
			PressEnter()
		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			PressPrimaryAction()
		// Resolving the last conflict asks whether to continue; this test stops short of that.
		t.ExpectPopup().Confirmation().
			Title(Contains("Continue")).
			Content(Contains("All conflicts are resolved.")).
			Cancel()

		// The conflict is resolved and the rebase is stopped at it: both panes ask the same.
		t.Views().Files().
			Focus().
			Press(keys.Files.AmendLastCommit)
		expectConflictMenu()

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("CI ○ two")).
			Press(keys.Commits.AmendToCommit)
		expectConflictMenu()
	},
})

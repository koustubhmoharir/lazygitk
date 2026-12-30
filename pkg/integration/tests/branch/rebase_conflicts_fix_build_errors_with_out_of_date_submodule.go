package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RebaseConflictsFixBuildErrorsWithOutOfDateSubmodule = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Rebase onto another branch, deal with the conflicts. While continue prompt is showing, fix build errors; get another prompt when continuing. Check that we don't stage submodules here.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.LocalBranchSortOrder = "recency"
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		// Start clean; the submodule will become out of date after rebase starts.
		shell.
			EmptyCommit("Initial commit").
			CloneIntoSubmodule("submodule", "submodule").
			Commit("Add submodule")

		shared.MergeConflictsSetup(shell)

		// Create an untracked file to verify that we don't try to stage it either
		shell.UpdateFile("untracked-file", "some untracked file")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().TopLines(
			Contains("first change"),
			Contains("original"),
		)

		t.Views().Branches().
			Focus().
			Lines(
				Contains("first-change-branch"),
				Contains("second-change-branch"),
				Contains("original-branch"),
				Contains("master"),
			).
			SelectNextItem().
			Press(keys.Branches.RebaseBranch)

		t.ExpectPopup().Menu().
			Title(Equals("Rebase")).
			Select(Contains("Rebase onto ").DoesNotContain("tracking").DoesNotContain("base branch")).
			Confirm()

		t.Common().AcknowledgeConflicts()

		// Start-only clean checks must not block recovery when a submodule
		// changes during the pause, nor auto-stage its new gitlink.
		t.Shell().
			AddFileInWorktreeOrSubmodule("submodule", "file", "content").
			CommitInWorktreeOrSubmodule("submodule", "add file in submodule")

		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("file")).
			PressEnter()

		t.Views().MergeConflicts().
			IsFocused().
			SelectNextItem().
			PressPrimaryAction()

		t.Views().Information().Content(Contains("Rebasing"))

		popup := t.ExpectPopup().Confirmation().
			Title(Equals("Continue")).
			Content(Contains("All conflicts are resolved. Continue the rebase?"))

		// While the popup is showing, fix some build errors
		t.Shell().UpdateFile("file", "make it compile again")

		// Continue
		popup.Confirm()

		t.Views().Files().
			Lines(
				Equals("▼ /"),
				Equals("  MM file").IsSelected(),
				Equals("   M submodule (submodule)"),
				Equals("  ?? untracked-file"),
			)

		t.ExpectPopup().Confirmation().
			Title(Equals("Continue")).
			Content(Contains("Some files have unstaged changes. Stage them and continue the rebase?")).
			Confirm()

		t.Views().Information().Content(DoesNotContain("Rebasing"))

		t.Views().Files().
			Lines(
				Equals("▼ /"),
				Equals("   M submodule (submodule)").IsSelected(),
				Equals("  ?? untracked-file"),
			)

		t.Views().Commits().
			Focus().
			TopLines(
				Contains("first change").IsSelected(),
				Contains("second-change-branch unrelated change"),
				Contains("second change"),
				Contains("original"),
			)

		t.Views().Main().
			Content(
				DoesNotContain("submodule").DoesNotContain("untracked-file"),
			)
	},
})

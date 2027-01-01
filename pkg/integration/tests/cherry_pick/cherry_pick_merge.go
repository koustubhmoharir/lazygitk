package cherry_pick

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CherryPickMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Cherry pick a merge commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.LocalBranchSortOrder = "recency"
	},
	SetupRepo: func(shell *Shell) {
		shell.
			EmptyCommit("base").
			NewBranch("first-branch").
			NewBranch("second-branch").
			CreateFileAndAdd("file1.txt", "content").
			Commit("one").
			CreateFileAndAdd("file2.txt", "content").
			Commit("two").
			Checkout("master").
			Merge("second-branch").
			Checkout("first-branch")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		baseOID := t.Git().GetCommitHash("first-branch")
		mergeOID := t.Git().GetCommitHash("master")
		firstParentOID := t.Git().GetCommitHash("master^1")
		t.Views().Branches().
			Focus().
			Lines(
				Contains("first-branch"),
				Contains("master"),
				Contains("second-branch"),
			).
			SelectNextItem().
			PressEnter()

		subCommits := t.Views().SubCommits().
			IsFocused().
			Lines(
				Contains("◎─╮ Merge branch 'second-branch'").IsSelected(),
				Contains("│ ○ two"),
				Contains("│ ○ one"),
				Contains("○─╯ base"),
			)

		// cherry-pick the merge commit, the selected one
		t.Common().CherryPickSelection(subCommits)
		t.Common().ChooseFirstCherryPickMergeParent()
		t.Common().ConfirmCherryPickList("refs/heads/first-branch", baseOID,
			CherryPickReviewRow(1, mergeOID, "Merge branch 'second-branch'")+" (relative to parent 1: "+firstParentOID+")",
		)

		t.Views().Commits().
			Focus().
			Lines(
				Contains("Merge branch 'second-branch'"),
				Contains("base").IsSelected(),
			).
			SelectPreviousItem()

		// The commit page compares a merge with its first parent, as the cherry-picked change does:
		// the totals and one line per file, with the lines each file adds.
		t.Views().Main().
			Content(Contains("Merge branch 'second-branch'")).
			ContainsLines(
				Contains("2 files changed +2 -0"),
				Contains("A file1.txt"),
				Contains("A file2.txt"),
			).
			Content(Contains("+ content")).
			Content(DoesNotContain("- content"))
	},
})

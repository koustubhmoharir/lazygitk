package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RewriteWithOtherBranchesListed = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Rewrites of the checked-out branch's oldest commit keep its base and leave other branches where they are, when those are listed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.38.0"),
	SetupConfig:  shared.OtherBranchesListedConfig,
	SetupRepo:    shared.OtherBranchesListedSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		otherHead := t.Git().GetCommitHash("other")
		newerHead := t.Git().GetCommitHash("newer")

		// The rows: n1 above HEAD, then the branch, then other's commits below its oldest one.
		t.Views().Commits().
			Focus().
			Lines(
				Contains("n1").IsSelected(),
				Contains("f3"),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			)

		// Reword the oldest commit: its base is master's base commit, which does not move.
		t.Views().Commits().
			NavigateToLine(Contains("f1")).
			Press(keys.Commits.RenameCommit)
		t.ExpectPopup().CommitMessagePanel().
			Title(Equals("Reword commit")).
			InitialText(Equals("f1")).
			Clear().
			Type("f1 reworded").
			Confirm()
		t.Views().Commits().
			Lines(
				Contains("f3"),
				Contains("f2"),
				Contains("f1 reworded"),
				Contains("n1"),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			)
		t.Git().SameCommitAs("feature~3", "master")
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)

		// a on the oldest commit amends it with what is staged.
		t.Shell().CreateFileAndAdd("amend.txt", "amended\n")
		t.Views().Files().
			Focus().
			Press(keys.Files.RefreshFiles).
			Lines(Contains("amend.txt"))
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("f1 reworded")).
			Press(keys.Commits.AmendToCommit)
		t.ExpectPopup().Confirmation().
			Title(Equals("Amend commit")).
			Content(Contains("Are you sure you want to amend this commit with your staged files?")).
			Confirm()
		t.Views().Commits().
			Lines(
				Contains("f3"),
				Contains("f2"),
				Contains("f1 reworded"),
				Contains("n1"),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			)
		t.Git().SameCommitAs("feature~3", "master")
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)

		// Setting the author of the oldest commit rewrites it the same way.
		t.Views().Commits().
			NavigateToLine(Contains("f1 reworded")).
			Press(keys.Commits.ResetCommitAuthor)
		t.ExpectPopup().Menu().
			Title(Equals("Amend commit attribute")).
			Select(Contains(" Set author")).
			Confirm()
		t.ExpectPopup().Prompt().
			Title(Contains("Set author")).
			Type("Jane Doe <jane@example.com>").
			Confirm()
		t.Git().SameCommitAs("feature~3", "master")
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)

		// g i from the branch starts from its base, and g i from the oldest commit from that
		// commit. Each pauses, and aborting leaves the branch where it was.
		t.Common().StartInteractiveRebaseForBranch()
		t.Views().Commits().
			Content(Contains("Pending rebase todos"))
		t.Common().AbortRebase()
		t.Git().SameCommitAs("feature~3", "master")
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)

		t.Views().Commits().
			NavigateToLine(Contains("f1 reworded"))
		t.Common().StartInteractiveRebaseFromSelection()
		t.Common().AbortRebase()
		t.Git().SameCommitAs("feature~3", "master")
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)

		// Dropping the oldest commit leaves the branch on the same base, with its other commits.
		t.Views().Commits().
			NavigateToLine(Contains("f1 reworded")).
			Press(keys.Universal.Remove)
		t.ExpectPopup().Confirmation().
			Title(Equals("Drop commit")).
			Content(Contains("Are you sure you want to drop the selected commit(s)?")).
			Confirm()
		t.Views().Commits().
			Lines(
				Contains("f3"),
				Contains("f2"),
				Contains("n1"),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			)
		t.Git().SameCommitAs("feature~2", "master")
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)
	},
})

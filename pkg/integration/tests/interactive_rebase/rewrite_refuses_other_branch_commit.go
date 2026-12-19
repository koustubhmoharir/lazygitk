package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RewriteRefusesOtherBranchCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Commands that rewrite history refuse a commit of another branch, or one above HEAD, with the reason, and change no ref",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.38.0"),
	SetupConfig:  shared.OtherBranchesListedConfig,
	SetupRepo:    shared.OtherBranchesListedSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		featureHead := t.Git().GetCommitHash("feature")
		otherHead := t.Git().GetCommitHash("other")
		newerHead := t.Git().GetCommitHash("newer")
		refusal := func(oid string) string {
			return "Not in the checked-out branch's history, so this can't change them: " + oid[:7]
		}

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

		// Drop: the refusal comes before the confirmation.
		t.Views().Commits().
			NavigateToLine(Contains("o2")).
			Press(keys.Universal.Remove)
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains(refusal(otherHead))).
			Confirm()

		// Amend: a staged change is not written into the other branch's commit.
		t.Shell().CreateFileAndAdd("amend.txt", "amended\n")
		t.Views().Commits().
			NavigateToLine(Contains("o2")).
			Press(keys.Commits.AmendToCommit)
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains(refusal(otherHead))).
			Confirm()

		// Reword: the message box does not open.
		t.Views().Commits().
			NavigateToLine(Contains("o2")).
			Press(keys.Commits.RenameCommit)
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains(refusal(otherHead))).
			Confirm()

		// Author edits: the refusal comes when the item is chosen, before the prompt.
		t.Views().Commits().
			NavigateToLine(Contains("o2")).
			Press(keys.Commits.ResetCommitAuthor)
		t.ExpectPopup().Menu().
			Title(Equals("Amend commit attribute")).
			Select(Contains(" Set author")).
			Confirm()
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains(refusal(otherHead))).
			Confirm()

		// g i: the selected item is disabled with the reason, and the branch item still works.
		t.Views().Commits().
			NavigateToLine(Contains("o2")).
			Press(keys.Commits.StartInteractiveRebase)
		t.ExpectPopup().Menu().
			Title(Equals("Start interactive rebase")).
			Select(Contains("From the selected commit")).
			Confirm()
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains(refusal(otherHead))).
			Confirm()

		// A commit above HEAD, on the newer branch, is refused too.
		t.Views().Commits().
			NavigateToLine(Contains("n1")).
			Press(keys.Universal.Remove)
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains(refusal(newerHead))).
			Confirm()

		t.Git().SameCommitAs("feature", featureHead)
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)
		t.Views().Commits().
			Lines(
				Contains("n1").IsSelected(),
				Contains("f3"),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			)
	},
})

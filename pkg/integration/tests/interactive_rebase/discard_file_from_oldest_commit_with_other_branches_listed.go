package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DiscardFileFromOldestCommitWithOtherBranchesListed = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discarding a file from the checked-out branch's oldest commit keeps its base and leaves other branches where they are, when those are listed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.38.0"),
	SetupConfig:  shared.OtherBranchesListedConfig,
	SetupRepo:    shared.OtherBranchesListedSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		otherHead := t.Git().GetCommitHash("other")
		newerHead := t.Git().GetCommitHash("newer")

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("f1")).
			PressEnter()

		// f1 adds f1.txt, which is the file discarded from the commit.
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("f1.txt")).
			Press(keys.Universal.OptionMenu)

		// Discarding from a commit has no key: it runs from the palette, with its confirmation.
		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Filter("Discard").Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Remove from commit")).
			Content(Equals("Remove the changes to f1.txt from " + t.Git().GetCommitHash("feature~2")[:8] + " \"f1\"? The change will be lost.\n\nThe 2 commits after it will be rebased, which may cause conflicts.")).
			Confirm()

		// f1 stays, now without its file, and the branch sits on the same base.
		t.Views().Commits().
			Focus().
			Lines(
				Contains("f3"),
				Contains("f2"),
				Contains("f1"),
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
		t.Git().CurrentBranchName("feature")
	},
})

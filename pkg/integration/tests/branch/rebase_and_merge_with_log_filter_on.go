package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RebaseAndMergeWithLogFilterOn = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "With a log filter on, r and m in Branches open their menus directly, since they act on the branch refs",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("base.txt", "base\n").Commit("base").
			NewBranch("feature").
			CreateFileAndAdd("feature.txt", "feature\n").Commit("feature commit").
			Checkout("master").
			CreateFileAndAdd("m1.txt", "m1\n").Commit("m1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A path filter on m1.txt hides the feature commit.
		commits := t.Views().Commits().Focus()
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("m1.txt").Confirm()
		commits.Lines(Contains("m1"))

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("feature")).
			Press(keys.Branches.RebaseBranch)
		t.ExpectPopup().Menu().
			Title(Equals("Rebase")).
			Cancel()

		t.Views().Branches().
			Press(keys.Branches.MergeIntoCurrentBranch)
		t.ExpectPopup().Menu().
			Title(Equals("Merge")).
			Cancel()

		// Both menus were cancelled, and the filter is still on.
		t.Views().Information().Content(Contains("Filtering by 'm1.txt'"))
		t.Views().Commits().Lines(Contains("m1"))
	},
})

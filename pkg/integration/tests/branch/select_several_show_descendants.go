package branch

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectSeveralShowDescendants = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default w d on a Branches selection shows the selected branches with their descendants, and a commit added to a selected branch appears after a refresh",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base").
			CreateFileAndAdd("m.txt", "m\n").Commit("m2")
		// The branches start at base, so that master's commit is not a descendant of them. The
		// dates fix the order of their commits in the list.
		for i, name := range []string{"charlie", "bravo", "alpha"} {
			shell.NewBranchFrom(name, "master~1").
				EmptyCommitWithDate(name+" commit", fmt.Sprintf("2024-01-%02d 10:00:00", i+1))
		}
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		branches := t.Views().Branches().Focus()
		space := config.Keybinding{"<space>"}
		down := config.Keybinding{"j"}

		branches.NavigateToLine(Contains("alpha")).Press(space)
		branches.Press(down).Press(down).Press(space)
		branches.ExplicitSelection(Contains("alpha"), Contains("charlie"))

		branches.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Commits().Lines(
			Contains("alpha commit"),
			Contains("charlie commit"),
		)
		t.Views().Information().Content(Contains("Showing 2 branches and their descendants"))

		// A commit added to alpha shows after a refresh: the scope follows the branch, so alpha's
		// tip is now the new commit, and the commit under it is an ancestor, not a descendant.
		t.Shell().Checkout("alpha").EmptyCommit("alpha two").Checkout("master")
		t.Views().Commits().Focus().Press(config.Keybinding{"<f5>"})
		t.Views().Commits().Lines(
			Contains("alpha two"),
			Contains("charlie commit"),
		)
	},
})

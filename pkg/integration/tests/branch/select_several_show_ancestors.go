package branch

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectSeveralShowAncestors = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default w a on a Branches selection shows the selected branches with their ancestors, and leaves out the unselected branch between them",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base").
			CreateFileAndAdd("m.txt", "m\n").Commit("m2")
		// The dates fix the order of the branches' commits in the list.
		for i, name := range []string{"charlie", "bravo", "alpha"} {
			shell.NewBranchFrom(name, "master").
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

		// w a shows alpha and charlie with their ancestors: bravo's commit is not among them.
		branches.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"a"})
		t.Views().Commits().Lines(
			Contains("alpha commit"),
			Contains("charlie commit"),
			Contains("m2"),
			Contains("base"),
		)
		t.Views().Information().Content(Contains("Showing 2 branches and their ancestors"))
	},
})

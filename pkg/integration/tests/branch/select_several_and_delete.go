package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectSeveralAndDelete = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default Branches selection: Space adds branches to an explicit set across an unselected row, and Delete deletes all of the set, also the branches that a filter hides",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base")
		for _, name := range []string{"alpha", "bravo", "charlie", "delta"} {
			shell.NewBranchFrom(name, "master").EmptyCommit(name + " commit")
		}
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		branches := t.Views().Branches().Focus()
		space := config.Keybinding{"<space>"}
		down := config.Keybinding{"j"}
		remove := config.Keybinding{"<delete>"}

		branches.Lines(
			Contains("master").IsSelected(),
			Contains("alpha"),
			Contains("bravo"),
			Contains("charlie"),
			Contains("delta"),
		)

		// Space on alpha and on charlie puts them in the set; bravo, between them, is not.
		branches.NavigateToLine(Contains("alpha")).Press(space)
		branches.Press(down).Press(down).Press(space)
		branches.ExplicitSelection(Contains("alpha"), Contains("charlie"))

		// A filter that hides both keeps them selected.
		branches.FilterOrSearch("delta").Lines(Contains("delta").IsSelected())

		// Delete on the set reviews both branches, and the review deletes them.
		branches.Press(remove)
		t.Common().ReviewBranchDeleteMenu("Delete 2 branches?").
			Select(MatchesRegexp(`^[[:space:]]*c → Delete local branches`)).
			Confirm()
		t.ExpectPopup().
			Confirmation().
			Title(Equals("Delete local branches")).
			Content(Contains("Delete 2 branches?").Contains("alpha").Contains("charlie")).
			Confirm()

		branches.Lines(Contains("delta").IsSelected()).PressEscape()
		branches.Lines(
			Contains("master"),
			Contains("bravo"),
			Contains("delta").IsSelected(),
		)
		branches.ExplicitSelection()
	},
})

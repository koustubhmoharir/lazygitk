package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ComparePairRefs = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "d d on two branches picked with Space across an unselected row: diverged ones are previewed with the checked-out branch on the left; related ones open at once",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base")
		shell.NewBranchFrom("old", "master")
		shell.NewBranchFrom("feature", "master").CreateFileAndAdd("feature.txt", "feature\n").Commit("feature commit")
		shell.Checkout("master")
		shell.CreateFileAndAdd("master.txt", "master\n").Commit("master commit")
		shell.RunCommand([]string{"git", "checkout", "-q", "--orphan", "island"})
		shell.CreateFileAndAdd("island.txt", "island\n").Commit("island commit")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		branches := t.Views().Branches().Focus()
		space := config.Keybinding{"<space>"}
		down := config.Keybinding{"j"}
		d := config.Keybinding{"d"}

		// The checked-out branch is the first row. master and feature diverged: the preview opens.
		branches.NavigateToLine(Contains("master")).Press(space)
		branches.Press(down).Press(space)
		branches.ExplicitSelection(Contains("master"), Contains("feature"))
		branches.Press(d)
		t.GlobalPress(config.Keybinding{"d"})
		t.ExpectPopup().Menu().Title(Equals("Compare revisions"))
		t.Views().Menu().Content(MatchesRegexp(`Left: [^\n]*master`).Contains("Right:"))
		t.Views().Menu().PressEnter()
		t.Views().CommitFiles().IsFocused().Title(Contains("master vs feature"))
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of master with feature.")).Confirm()
		branches.IsFocused().Press(config.Keybinding{"<esc>"})
		branches.ExplicitSelection()

		// old is contained in feature, with island, which is not selected, between them:
		// the two open at once, the older on the left.
		branches.NavigateToLine(Contains("feature")).Press(space)
		branches.Press(down).Press(down).Press(space)
		branches.ExplicitSelection(Contains("feature"), Contains("old"))
		branches.Press(d)
		t.GlobalPress(config.Keybinding{"d"})
		t.Views().CommitFiles().IsFocused().Title(Contains("old vs feature"))
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of old with feature.")).Confirm()
		branches.IsFocused()
	},
})

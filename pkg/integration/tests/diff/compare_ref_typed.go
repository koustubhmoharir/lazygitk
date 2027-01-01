package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CompareRefTyped = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "d c on a branch takes a typed branch name, and the ancestor is the left side of the preview, whose s swaps the sides",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base")
		shell.NewBranchFrom("old", "master")
		shell.NewBranchFrom("feature", "master").CreateFileAndAdd("feature.txt", "feature\n").Commit("feature commit")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		branches := t.Views().Branches().Focus()

		branches.NavigateToLine(Contains("feature")).Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("Compare feature with:")).Type("old").Confirm()
		t.ExpectPopup().Menu().Title(Equals("Compare revisions"))
		// old is contained in feature, so it is on the left whatever was selected.
		t.Views().Menu().Content(MatchesRegexp(`LEFT: [^\n]*old`).Contains("RIGHT:"))
		t.Views().Menu().Content(MatchesRegexp(`RIGHT: [^\n]*feature`))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.Views().Menu().Content(MatchesRegexp(`LEFT: [^\n]*feature`).Contains("RIGHT:"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.Views().Menu().PressEnter()
		t.Views().CommitFiles().IsFocused().Title(Contains("old vs feature"))
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of old with feature.")).Confirm()
		branches.IsFocused()
	},
})

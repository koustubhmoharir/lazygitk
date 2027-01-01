package remote

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectSeveralBranches = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default Remote branches selection: Space adds branches to an explicit set across an unselected row, a plain move keeps it, and t c clears it",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.RemoteBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CloneIntoRemote("origin").EmptyCommit("base")
		for _, name := range []string{"alpha", "bravo", "charlie", "delta"} {
			shell.NewBranchFrom(name, "master").EmptyCommit(name+" commit").PushBranch("origin", name)
		}
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		space := config.Keybinding{"<space>"}
		down := config.Keybinding{"j"}

		t.Views().Remotes().Focus().
			NavigateToLine(Contains("origin")).
			PressEnter()
		remoteBranches := t.Views().RemoteBranches().IsFocused()

		remoteBranches.NavigateToLine(Contains("alpha")).Press(space)
		remoteBranches.Press(down).Press(down).Press(space)
		remoteBranches.ExplicitSelection(Contains("alpha"), Contains("charlie"))

		// A plain move does not change the set.
		remoteBranches.Press(down)
		remoteBranches.ExplicitSelection(Contains("alpha"), Contains("charlie"))

		remoteBranches.Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"c"})
		remoteBranches.ExplicitSelection()
	},
})

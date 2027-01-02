package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectSeveralClear = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "While Branches holds a set, a command on the cursor branch is disabled with 'Clear the selection first with t c.'; t c and Escape each clear the set",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base")
		for _, name := range []string{"alpha", "bravo", "charlie"} {
			shell.NewBranchFrom(name, "master").EmptyCommit(name + " commit")
		}
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		branches := t.Views().Branches().Focus()
		space := config.Keybinding{"<space>"}
		down := config.Keybinding{"j"}
		disabled := Equals("Disabled: Clear the selection first with t c.")

		branches.NavigateToLine(Contains("alpha")).Press(space)
		branches.Press(down).Press(down).Press(space)
		branches.ExplicitSelection(Contains("alpha"), Contains("charlie"))

		// Rename acts on one branch, so it is disabled while the set holds branches, and the set stays.
		branches.Press(keys.Branches.RenameBranch)
		t.ExpectToast(disabled)
		branches.ExplicitSelection(Contains("alpha"), Contains("charlie"))

		// t c clears the set, and then Space starts a new one.
		branches.Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"c"})
		branches.ExplicitSelection()
		branches.NavigateToLine(Contains("bravo")).Press(space)
		branches.ExplicitSelection(Contains("bravo"))

		// Escape clears the set too.
		branches.Press(config.Keybinding{"<esc>"})
		branches.ExplicitSelection()
	},
})

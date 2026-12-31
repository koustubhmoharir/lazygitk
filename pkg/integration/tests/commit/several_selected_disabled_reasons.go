package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SeveralSelectedDisabledReasons = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With several commits selected, checkout, detached checkout and create or move say why they are unavailable",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(3)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		commits := t.Views().Commits()
		// The first Escape clears the menu's filter, the second closes the menu.
		closeKeybindings := func() {
			t.ExpectPopup().Menu().Title(Equals("Keybindings")).Cancel()
			t.ExpectPopup().Menu().Title(Equals("Keybindings")).Cancel()
		}
		commits.Focus().
			NavigateToLine(Contains("commit-03")).
			Press(keys.Universal.RangeSelectDown)

		commits.Press(keys.Commits.CheckoutCommit)
		t.ExpectToast(Equals("Disabled: Several commits are selected. Only one can be checked out."))

		commits.Press(keys.Universal.OptionMenu)
		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Filter("Checkout detached HEAD").
			Confirm()
		t.ExpectToast(Equals("Disabled: Several commits are selected. Only one can be checked out."))
		closeKeybindings()

		commits.Press(keys.Universal.OptionMenu)
		t.ExpectPopup().Menu().
			Title(Equals("Keybindings")).
			Filter("Create/move branch here").
			Confirm()
		t.ExpectToast(Equals("Disabled: Several commits are selected. Select the one to create or move a branch to."))
		closeKeybindings()
	},
})

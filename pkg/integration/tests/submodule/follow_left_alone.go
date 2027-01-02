package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowLeftAlone = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A submodule at its own commit is left there by a checkout, with a notice",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.RunCommand([]string{"git", "-C", "lib", "commit", "--allow-empty", "-m", "own commit"})
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		switchToBranch(t, "old")

		t.ExpectPopup().Alert().
			Title(Equals("Submodules not updated")).
			Content(Contains("lib was not updated, because it was not at the recorded commit before.")).
			Confirm()
		t.Views().Files().Lines(Contains("lib (submodule)"))
		expectSubmodule(t, "v2\n", true)
		t.Git().CurrentBranchName("old")
	},
})

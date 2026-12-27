package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowRefused = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When Git refuses to update a submodule after a checkout, its error is shown and nothing is lost",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.UpdateFile("lib/file", "local change\n")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		switchToBranch(t, "old")

		t.ExpectPopup().Alert().
			Title(Equals("Submodules not updated")).
			Content(Contains("lib: ").Contains("would be overwritten by checkout")).
			Confirm()
		t.Git().CurrentBranchName("old")
		t.Views().Files().Lines(Contains("lib (submodule)"))
		expectSubmodule(t, "local change\n", true)
	},
})

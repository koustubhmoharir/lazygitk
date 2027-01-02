package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var OpenLinkFailure = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When opening links via the OS fails, show a dialog instead.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().OS.OpenLink = "exit 42"
	},
	SetupRepo: func(shell *Shell) {},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Fork: the link to donate is on the Status page, not in the status bar.
		t.Views().Status().Focus()
		t.Views().Main().Content(Contains("Donate to Jesse Duffield: https://github.com/sponsors/jesseduffield"))
		// The line above it takes two rows.
		t.Views().Main().Click(len("Donate to Jesse Duffield: "), 3)

		t.ExpectPopup().Confirmation().
			Title(Equals("Error")).
			Content(Equals("Can't open https://github.com/sponsors/jesseduffield: bash -c \"exit 42\" failed with exit code 42 and printed nothing.")).
			Confirm()
	},
})

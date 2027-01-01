package filter_by_message

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var TypeMessage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by a message that contains a text, ignoring case",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		commonSetup(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"m"})

		t.ExpectPopup().Prompt().
			Title(Equals("Text to find in commit messages:")).
			Clear().
			Type("retry").
			Confirm()

		commits.
			IsFocused().
			Lines(
				Contains("RETRY: upper case"),
				Contains("retry backoff"),
				Contains("Fix retry loop"),
			)

		t.Views().Information().Content(Contains("Message: retry"))
	},
})

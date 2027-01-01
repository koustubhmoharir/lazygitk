package filter_by_message

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CombineWithAuthor = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A message filter and an author filter combine, and replacing one keeps the other",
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
		t.Views().Menu().Press(config.Keybinding{"u"})
		t.ExpectPopup().Prompt().
			Title(Equals("Author to filter by (part of the name or email):")).
			Clear().
			Type("Ann").
			SuggestionLines(Equals("Ann <ann@email.com>")).
			ConfirmFirstSuggestion()

		commits.
			IsFocused().
			Lines(
				Contains("Unrelated change"),
				Contains("Fix retry loop"),
			)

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
				Contains("Fix retry loop"),
			)

		t.Views().Information().Content(Contains("Message: retry · Author: Ann <ann@email.com>"))

		// A new message replaces the old one, and the author stays.
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"m"})
		t.ExpectPopup().Prompt().
			Title(Equals("Text to find in commit messages:")).
			Clear().
			Type("unrelated").
			Confirm()

		commits.
			IsFocused().
			Lines(
				Contains("Unrelated change"),
			)

		t.Views().Information().Content(Contains("Message: unrelated · Author: Ann <ann@email.com>"))

		// Confirming the author prompt with nothing removes the author only.
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"u"})
		t.ExpectPopup().Prompt().
			Title(Equals("Author to filter by (part of the name or email):")).
			Clear().
			Confirm()

		commits.
			IsFocused().
			Lines(
				Contains("Unrelated change"),
			)

		t.Views().Information().Content(Contains("Message: unrelated"))
	},
})

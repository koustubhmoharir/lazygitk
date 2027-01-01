package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var FindAddedAndRemoved = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits that add or remove a text, case-sensitively, in the whole history",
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
		t.Views().Menu().Press(config.Keybinding{"t"})

		t.ExpectPopup().Prompt().
			Title(Equals("Added or removed text to find:")).
			Clear().
			Type("needle").
			Confirm()

		commits.
			IsFocused().
			Lines(
				Contains("remove needle"),
				Contains("add needle"),
			)

		t.Views().Information().Content(Contains("Text: needle"))

		// The list is empty, and says why, when no commit matches.
		commits.Press(config.Keybinding{"w"})
		t.Views().Menu().Press(config.Keybinding{"t"})
		t.ExpectPopup().Prompt().
			Title(Equals("Added or removed text to find:")).
			InitialText(Equals("needle")).
			Clear().
			Type("no such text").
			Confirm()
		t.Views().Information().Content(Contains("Text: no such text"))
		commits.IsFocused().IsEmpty()
		t.Views().Main().Content(Contains("No commit found"))

		// The search is over, so Escape removes the filter.
		commits.PressEscape()
		commits.IsFocused().LineCount(EqualsInt(5))
		t.Views().Information().Content(DoesNotContain("Text:"))
	},
})

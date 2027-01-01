package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var EmptyPromptRemovesText = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Confirming an empty text prompt removes the text filter and shows the whole log",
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

		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"t"})
		t.ExpectPopup().Prompt().
			Title(Equals("Added or removed text to find:")).
			InitialText(Equals("needle")).
			Clear().
			Confirm()

		commits.
			IsFocused().
			Lines(
				Contains("plain"),
				Contains("upper Needle"),
				Contains("remove needle"),
				Contains("add hay"),
				Contains("add needle"),
			)

		t.Views().Information().Content(DoesNotContain("Text:"))
	},
})

package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceSkipsUnchangedLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "An unchanged line that has the text does not count: the page lands on the added line with the text",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("f.txt", "needle old\nother\n")
		shell.Commit("initial")

		shell.CreateFileAndAdd("f.txt", "needle old\nother\nneedle new\n")
		shell.Commit("change")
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

		commits.Lines(
			Contains("change"),
			Contains("initial"),
		)

		t.Views().Main().
			SelectedLine(Contains("+ needle new"))
	},
})

package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceChangesWithCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Moving to another commit shows its page at its own first occurrence",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		commitFile(shell, "a.txt", "one needle\n", "first commit", 1)
		commitFile(shell, "b.txt", "two needle\n", "second commit", 2)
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
			Lines(
				Contains("second commit"),
				Contains("first commit"),
			)
		t.Views().Main().SelectedLine(Contains("two needle"))

		commits.
			Focus().
			SelectNextItem()

		t.Views().Main().SelectedLine(Contains("one needle"))
	},
})

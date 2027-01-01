package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceF3FromCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "F3 in Commits moves the commit's page to its next occurrence, and Commits keeps the focus",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a.txt", "")
		shell.Commit("initial")

		shell.CreateFileAndAdd("a.txt", "first needle\n")
		shell.CreateFileAndAdd("b.txt", "second needle\n")
		shell.Commit("two files")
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

		t.Views().Main().SelectedLine(Contains("first needle"))

		commits.
			IsFocused().
			Press(keys.Universal.NextMatch)

		t.Views().Main().SelectedLine(Contains("second needle"))
		commits.IsFocused()
	},
})

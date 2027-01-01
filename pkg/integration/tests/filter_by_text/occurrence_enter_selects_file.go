package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceEnterSelectsFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter on a commit selects its first file that names the text, and shows the occurrence in it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a.txt", "")
		shell.Commit("initial")

		shell.CreateFileAndAdd("a.txt", "plain\n")
		shell.CreateFileAndAdd("b.txt", "needle here\n")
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

		commits.PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			ContainsLines(
				Contains("a.txt"),
				Contains("b.txt"),
			).
			SelectedLine(Contains("b.txt"))

		t.Views().Main().
			SelectedLine(Contains("needle here"))
	},
})

package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceRemovingFilterRemovesMarks = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Removing the text filter removes its occurrences, so F3 does nothing in the page",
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

		commits.PressEscape()
		commits.IsFocused().LineCount(EqualsInt(2))

		// The page is an ordinary one again: it is entered at its top, and not at the occurrence.
		commits.Press(keys.Universal.FocusMainView)
		t.Views().Main().IsFocused().SelectedLine(Contains("commit "))
	},
})

package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceSearchReplaces = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A search in the page replaces the occurrences of the text filter, which F3 then goes to as a search",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a.txt", "")
		shell.Commit("initial")

		shell.CreateFileAndAdd("a.txt", "first needle\n")
		shell.CreateFileAndAdd("b.txt", "second needle and more\n")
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

		t.Views().Main().
			SelectedLine(Contains("first needle"))

		commits.Press(keys.Universal.FocusMainView)

		t.Views().Main().
			SelectedLine(Contains("first needle")).
			FilterOrSearch("more")

		t.Views().Main().
			SelectedLine(Contains("second needle and more"))
		t.Views().Search().Content(Contains("matches for 'more' (1 of 1)"))
	},
})

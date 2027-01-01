package filter_by_text

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceRefreshKeepsPlace = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "After the page is scrolled from its occurrence, a refresh keeps the place and does not go back to the occurrence",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a.txt", "")
		shell.Commit("initial")

		shell.CreateFileAndAdd("big.txt", strings.Repeat("filler line\n", 40))
		shell.CreateFileAndAdd("small.txt", "plain\nneedle here\n")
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
			SelectedLine(Contains("needle here"))

		commits.Press(keys.Universal.FocusMainView)

		t.Views().Main().
			SelectedLine(Contains("needle here")).
			SelectPreviousItem().
			SelectedLine(DoesNotContain("needle here"))

		t.GlobalPress(config.Keybinding{"<f5>"})

		t.Views().Main().
			SelectedLine(DoesNotContain("needle here"))
	},
})

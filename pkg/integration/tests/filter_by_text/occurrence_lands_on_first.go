package filter_by_text

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OccurrenceLandsOnFirst = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A commit that the text filter finds opens at the first occurrence, in a later file of the commit",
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

		commits.
			IsFocused().
			Lines(
				Contains("two files"),
			)
		t.Views().Main().
			SelectedLine(Contains("needle here"))
	},
})

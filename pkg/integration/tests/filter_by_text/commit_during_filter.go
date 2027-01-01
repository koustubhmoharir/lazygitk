package filter_by_text

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CommitDuringFilter = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A commit made during a text filter appears after a refresh when it matches, and not when it does not",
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

		t.Shell().CreateFileAndAdd("e.txt", "needle\n")
		t.Shell().Commit("add needle again")
		t.Shell().CreateFileAndAdd("f.txt", "plain two\n")
		t.Shell().Commit("plain two")

		t.GlobalPress(config.Keybinding{"<f5>"})

		commits.
			Focus().
			Lines(
				Contains("add needle again"),
				Contains("remove needle"),
				Contains("add needle"),
			)
	},
})

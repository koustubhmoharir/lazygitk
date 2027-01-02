package ui

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SuggestionsLongList = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A list of suggestions longer than its view is drawn as it is opened, narrowed and scrolled",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		for i := range 40 {
			shell.CreateFileAndAdd(fmt.Sprintf("file%02d.txt", i), "")
		}
		shell.Commit("one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused().Press(keys.Universal.FilteringMenu)
		t.ExpectPopup().Menu().Title(Equals("Filter the log")).Select(Contains("Enter path to filter by")).Confirm()

		// The first suggestions come before the view has its size.
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).
			SuggestionTopLines(Equals("file00.txt"), Equals("file01.txt"), Equals("file02.txt")).
			Type("file3").
			SuggestionTopLines(Equals("file30.txt"), Equals("file31.txt")).
			Clear().
			Type("file").
			SuggestionTopLines(Equals("file00.txt"), Equals("file01.txt"))

		t.Views().Prompt().Press(keys.Universal.TogglePanel)
		t.Views().Suggestions().IsFocused().
			ScrollWheelDown().
			Content(Contains("file11.txt")).
			NavigateToLine(Equals("file25.txt")).
			SelectedLineIsVisible().
			Press(keys.Universal.GotoBottom).
			SelectedLine(Equals("file39.txt")).
			Press(keys.Universal.GotoTop).
			SelectedLine(Equals("file00.txt"))
	},
})

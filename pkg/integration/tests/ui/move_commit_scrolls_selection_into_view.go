package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var MoveCommitScrollsSelectionIntoView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Moving a todo down in an interactive rebase scrolls it into view if it isn't visible",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(40)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("commit-01")).
			Tap(func() {
				t.Common().StartInteractiveRebaseFromSelection()
			}).
			NavigateToLine(Contains("commit-40")).
			SelectedLine(Contains("commit-40")).
			// Scroll the selected todo out of view with the mouse wheel
			ScrollWheelDown().
			ScrollWheelDown().
			OriginY(4).
			Press(keys.Commits.MoveDownCommit).
			SelectedLine(Contains("commit-40")).
			// The header of the pending todos takes the first row, so the moved todo is at index 2
			SelectedLineIdx(2).
			SelectedLineIsVisible()
	},
})

package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphSelection = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "A collapsed row is never partly selected: a selected commit splits its sequence, a sequence selected as a whole collapses to one selected row, and Space and a Shift range take all of a row",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "root", "n1", "n2", "n3", "n4", "n5", "n6", "n7", "head")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		space := config.Keybinding{"<space>"}
		esc := config.Keybinding{"<esc>"}
		right := config.Keybinding{"<right>"}
		left := config.Keybinding{"<left>"}
		shiftDown := config.Keybinding{"J"}

		commits := t.Views().Commits().Focus()
		pressPrefixed(t, commits, "w", "s")
		commits.Lines(Contains("head"), Contains("7 commits"), Contains("root"))

		// Right expands the row; Space on one commit and Left leave it on a row of its
		// own, with the stretches on both sides collapsed separately.
		commits.NavigateToLine(Contains("7 commits")).Press(right)
		commits.LineCount(EqualsInt(9))
		commits.NavigateToLine(Contains("n4")).Press(space)
		commits.Press(left)
		commits.Lines(
			Contains("head"),
			Contains("3 commits"),
			Contains("n4").IsSelected(),
			Contains("3 commits"),
			Contains("root"),
		)
		commits.ExplicitSelection(Contains("n4")).Subtitle(Equals("1 selected"))

		// Space on a row selects all its commits.
		// The newer of the two rows is below head.
		commits.SelectPreviousItem().SelectedLine(Contains("3 commits")).Press(space)
		commits.Subtitle(Equals("4 selected"))
		commits.SelectNextItem().SelectNextItem().SelectedLine(Contains("3 commits")).Press(space)
		commits.Subtitle(Equals("7 selected"))
		commits.ExplicitSelection(Contains("3 commits"), Contains("n4"), Contains("3 commits"))

		// The whole sequence is selected, so Left makes it one selected row.
		commits.Press(right)
		commits.LineCount(EqualsInt(7))
		commits.Press(left)
		commits.Lines(Contains("head"), Contains("7 commits").IsSelected(), Contains("root"))
		commits.ExplicitSelection(Contains("7 commits")).Subtitle(Equals("7 selected"))

		// Space on it deselects all of them, and again selects all.
		commits.Press(space)
		commits.ExplicitSelection().Subtitle(Equals(""))
		commits.Press(space)
		commits.ExplicitSelection(Contains("7 commits")).Subtitle(Equals("7 selected"))
		commits.Press(esc)

		// A Shift range across the row holds head, the seven and root.
		commits.NavigateToLine(Contains("head")).Press(shiftDown).Press(shiftDown)
		commits.ExplicitSelection(Contains("head"), Contains("7 commits"), Contains("root"))
		commits.Press(space)
		commits.Subtitle(Equals("9 selected"))
	},
})

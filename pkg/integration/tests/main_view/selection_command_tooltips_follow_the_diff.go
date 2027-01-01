package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectionCommandTooltipsFollowTheDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The tooltips of the selection commands describe what they do over the diff they are offered on",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("one")

		shell.UpdateFile("file1", "one\nTWO\nthree\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Over the working tree's diff the keys that act on lines are not offered, so the palette
		// has no Stage for Space, and none for x either.
		t.Views().Files().
			Focus().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		// The palette is filtered rather than scrolled to each item, which is far down it.
		palette := t.ExpectPopup().Menu().Title(Equals("Keybindings"))
		palette.Filter("Stage")
		t.Views().Menu().Content(DoesNotContain("<space> → Stage"))
		// Escape clears the filter, and a second Escape closes the palette.
		palette.Cancel()
		palette.Cancel()

		t.Views().Main().PressEscape()

		// Over a commit's diff Space builds a custom patch, which is not the index, so its
		// tooltip says so. Nothing takes lines out of the commit itself.
		t.Views().Commits().
			Focus().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		palette = t.ExpectPopup().Menu().Title(Equals("Keybindings"))
		palette.Filter("Toggle lines in patch")
		t.Views().Menu().SelectedLine(Contains("Toggle lines in patch"))
		// The fixture gives the command two keys, and the tooltip lists only them.
		palette.Tooltip(Equals("Keybindings: <ctrl+alt+t>, <space>"))
		palette.Cancel()
		palette.Filter("Remove lines from commit")
		t.Views().Menu().Content(DoesNotContain("Remove lines from commit"))
		palette.Cancel()
		palette.Cancel()
	},
})

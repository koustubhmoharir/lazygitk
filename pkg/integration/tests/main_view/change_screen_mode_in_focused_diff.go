package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ChangeScreenModeInFocusedDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enlarge the focused diff, which keeps the comparison it shows",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// The first line is staged, so the second is the only change left unstaged.
		shell.CreateFileAndAdd("file", "first line\n")
		shell.UpdateFile("file", "first line\nsecond line")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			Focus().
			Press(keys.Universal.FocusMainView)

		// The built-in view shows the file as one comparison at a time, in tabs: the
		// staged comparison is the one that has the first line only.
		t.Views().Main().
			IsFocused().
			Tabs("Empty vs Work", "Empty vs Stgd", "Stgd vs Work").
			SelectedTab(Equals("Empty vs Work")).
			Content(Contains("+ first line")).
			Content(Contains("+ second line")).
			Press(config.Keybinding{"<c-pgdown>"}).
			Press(config.Keybinding{"<c-pgdown>"}).
			SelectedTab(Equals("Stgd vs Work")).
			Content(Contains("+ second line").DoesNotContain("+ first line")).
			Press(keys.Universal.NextScreenMode).
			Tap(func() {
				// Half screen: the side panels are gone, the diff is not.
				t.Views().AppStatus().IsInvisible()
				t.Views().Main().IsVisible()
			}).
			SelectedTab(Equals("Stgd vs Work")).
			Content(Contains("+ second line").DoesNotContain("+ first line")).
			Press(keys.Universal.NextScreenMode).
			Tap(func() {
				// Full screen: the focused view has the window to itself, and it is still
				// the comparison that was shown.
				t.Views().AppStatus().IsInvisible()
				t.Views().Main().
					IsFocused().
					SelectedTab(Equals("Stgd vs Work")).
					// Side by side the added line has no sign, and the context is on both sides.
					Content(Contains("second line"))
			})
	},
})

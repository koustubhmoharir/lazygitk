package main_view

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectBelowALongDiffstat = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A commit whose change is below a long diffstat: a jump to the change finds and selects it, and a commit with no change selects its header",
	ExtraCmdArgs: []string{},
	Skip:         false,
	// A short terminal, so that the diffstat below fills more than the screenful the
	// first paint reveals, and the diff itself is longer than the initial read of it.
	Width:  100,
	Height: 20,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		for i := range 40 {
			shell.CreateFileAndAdd(fmt.Sprintf("file%02d", i+1), "one\ntwo\nthree\n")
		}
		shell.Commit("first commit")
		for i := range 40 {
			shell.UpdateFileAndAdd(fmt.Sprintf("file%02d", i+1), "one\nTWO\nthree\n")
		}
		shell.Commit("touch every file")
		shell.EmptyCommit("nothing to see here")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A commit with no change has nothing to select but its own header, which is where the
		// cursor sits on the commit's page.
		t.Views().Commits().
			Focus().
			Lines(
				Contains("nothing to see here").IsSelected(),
				Contains("touch every file"),
				Contains("first commit"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("commit "),
			).
			PressEscape()

		// The commit below it has plenty to select, even though none of it is among
		// the diffstat the first paint shows.
		t.Views().Commits().
			IsFocused().
			SelectNextItem()

		t.Views().Main().Content(Contains("40 files changed"))

		t.Views().Commits().
			Press(keys.Universal.FocusMainView)

		// A jump reads the first change, which is far below the diffstat, and selects it.
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- two"),
			)
	},
})

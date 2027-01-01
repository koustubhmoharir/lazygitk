package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SelectVisibleHunkOnFocusingMainView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Focusing the main view picks a change that is on screen, and a click on its number the whole block, leaving the diff where it is",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// One line per scroll, so that the test can put the top of the view exactly
		// where it wants it, and enough context to scroll about within one hunk.
		cfg.GetUserConfig().Gui.ScrollHeight = 1
		cfg.GetUserConfig().Git.DiffContextSize = 20
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 80)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%02d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")

		for _, i := range []int{10, 20, 70} {
			lines[i-1] = strings.ToUpper(lines[i-1])
		}
		shell.UpdateFile("file1", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		scrollDown := func(lines int) {
			for range lines {
				t.Views().Files().Press(keys.Universal.ScrollDownMain)
			}
		}

		t.Views().Files().IsFocused()

		// The top of the view is the second line of the first change block, so that is the
		// first changed line on screen.
		scrollDown(10)

		t.Views().Main().
			OriginY(10).
			Tap(func() {
				t.Views().Files().Press(keys.Universal.FocusMainView)
			}).
			IsFocused().
			SelectedLines(
				Contains("+ LINE10"),
			).
			OriginY(10).
			PressEscape()

		// Now no block begins on screen: the second one starts just above the top and the
		// third change is far below. Only the second half of that block is on screen, so
		// its line there is selected, since the view stays put.
		scrollDown(11)

		t.Views().Main().
			OriginY(21).
			Tap(func() {
				t.Views().Files().Press(keys.Universal.FocusMainView)
			}).
			IsFocused().
			SelectedLines(
				Contains("+ LINE20"),
			).
			SelectedLineIdx(21).
			OriginY(21).
			PressEscape()

		// And a click on the line number of a block that begins above the viewport selects the
		// whole block without pulling the view up to its start either.
		t.Views().Main().
			Click(0, 0).
			IsFocused().
			SelectedLines(
				Contains("- line20"),
				Contains("+ LINE20"),
			).
			OriginY(21)
	},
})

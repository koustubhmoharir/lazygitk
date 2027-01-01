package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var KeepPositionInBothPanesWhenChangingContextSize = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Changing the diff's context size keeps the place in the staged comparison too, not only in the working one",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 40)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%02d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")

		// Four changes, far enough apart that they stay four hunks as the context
		// size grows.
		for _, i := range []int{5, 15, 25, 35} {
			lines[i-1] = strings.ToUpper(lines[i-1])
		}
		shell.UpdateFile("file1", strings.Join(lines, "\n")+"\n")
		shell.GitAddAll()
		// And one unstaged change, which the staged comparison does not show.
		lines[39] = strings.ToUpper(lines[39])
		shell.UpdateFile("file1", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The context size is t d + and t d - in the built-in view, where } and { go to the
		// next and the previous file.
		pressPath := func(view *ViewDriver, path ...string) {
			view.Press(config.Keybinding{path[0]})
			for _, key := range path[1:] {
				t.Views().Menu().Press(config.Keybinding{key})
			}
		}
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		// The staged comparison is the one that has the staged changes, as the lower pane had.
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<c-pgdown>"}).
			SelectedTab(MatchesRegexp(` vs Stgd$`)).
			Press(config.Keybinding{"]"}).
			Press(config.Keybinding{"]"}).
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- line35"),
			).
			// The diff is longer than the view, so getting to the last hunk scrolled
			// it: the selected line sits 18 rows down the screen.
			SelectedLineIdx(31).
			OriginY(13).
			Tap(func() { pressPath(t.Views().Main(), "t", "d", "+") }).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 4"))
			}).
			// A context line more on either side of each of the hunks above, and above
			// this one, pushes the selected line six lines further into the diff. The
			// view follows it, so it is still the same line on the same screen row (31 - 13 = 37 - 19).
			SelectedLines(
				Contains("- line35"),
			).
			SelectedLineIdx(37).
			OriginY(19).
			Tap(func() { pressPath(t.Views().Main(), "t", "d", "-") }).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 3"))
			}).
			Tap(func() { pressPath(t.Views().Main(), "t", "d", "-") }).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 2"))
			}).
			// And the same the other way (24 - 6).
			SelectedLines(
				Contains("- line35"),
			).
			SelectedLineIdx(24).
			OriginY(6).
			// Leaving the view gives up the selection but not the scroll position, and
			// with no selection to keep, it is the middle visible line that stays put.
			PressEscape()

		t.Views().Files().
			IsFocused().
			Tap(func() { pressPath(t.Views().Files(), "t", "d", "+") }).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 3"))
			})

		// The view goes on by the lines that the hunks above the middle visible line gain.
		t.Views().Main().
			SelectionIsHidden().
			OriginY(11)
	},
})

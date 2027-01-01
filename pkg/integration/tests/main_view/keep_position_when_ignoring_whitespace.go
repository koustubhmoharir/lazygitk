package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var KeepPositionWhenIgnoringWhitespace = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ignoring whitespace keeps the line you were looking at where it was, even when it turns into a context line",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 60)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%02d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")
		// Real changes in a run of hunk-sized blocks above the target, which keep the view
		// scrolled down by the time the target is reached: a whitespace-only change at 21
		// that ignoring whitespace takes out, and a real change at 30 with a whitespace-only
		// one in its hunk.
		for _, i := range []int{1, 3, 5, 7, 9, 11, 13, 30} {
			lines[i-1] = strings.ToUpper(lines[i-1])
		}
		lines[20] = " " + lines[20]
		lines[31] = lines[31] + " "
		shell.UpdateFile("file1", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		pressPath := func(view *ViewDriver, path ...string) {
			view.Press(config.Keybinding{path[0]})
			for _, key := range path[1:] {
				t.Views().Menu().Press(config.Keybinding{key})
			}
		}
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused()
		for range 8 {
			t.Views().Main().Press(config.Keybinding{"]"})
		}
		t.Views().Main().
			SelectedLines(
				Contains("- line30"),
			).
			SelectedLineIdx(36).
			OriginY(15)
		// The hunk above this one held nothing but a whitespace change, so it is gone and
		// has taken nine lines of diff with it. This is still the line we were on, on the
		// row we were on.
		pressPath(t.Views().Main(), "t", "d", "w")
		t.Views().Main().
			SelectedLines(
				Contains("- line30"),
			).
			SelectedLineIdx(27).
			OriginY(6)
		// And back again, whitespace and all.
		pressPath(t.Views().Main(), "t", "d", "w")
		t.Views().Main().
			SelectedLines(
				Contains("- line30"),
			).
			SelectedLineIdx(36).
			OriginY(15).
			// The whitespace-only change further down this hunk is a line of the file
			// like any other: ignoring whitespace shows it as context instead of as a
			// change, and that is still where we are.
			Press(config.Keybinding{"]"}).
			Press(keys.Universal.NextItem).
			SelectedLines(
				Contains("+ line32"),
			).
			SelectedLineIdx(40).
			OriginY(21)
		pressPath(t.Views().Main(), "t", "d", "w")
		t.Views().Main().
			SelectedLines(
				Contains(" line32"),
			).
			SelectedLineIdx(30).
			OriginY(11)
	},
})

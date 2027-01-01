package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var KeepPositionWhenIgnoringWhitespaceRemovesIt = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Ignoring whitespace where that takes the line you were on out of the diff lands on the nearest line it kept",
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
		shell.CreateFileAndAdd("file2", "one\ntwo\nthree\n")
		shell.Commit("one")

		// Real changes at lines 5, 15 and 25, and a whitespace-only one at 35, far
		// enough apart to be hunks of their own.
		for _, i := range []int{5, 15, 25} {
			lines[i-1] = strings.ToUpper(lines[i-1])
		}
		lines[34] = " " + lines[34]
		shell.UpdateFile("file1", strings.Join(lines, "\n")+"\n")

		// Nothing but reindentation, so ignoring whitespace leaves no diff at all.
		shell.UpdateFile("file2", "  one\n  two\n  three\n")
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
			SelectNextItem().
			SelectedLine(Contains("file1")).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"]"}).
			Press(config.Keybinding{"]"}).
			Press(config.Keybinding{"]"}).
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- line35"),
			).
			SelectedLineIdx(31).
			OriginY(13)
		// That hunk was a whitespace change and nothing else, so ignoring whitespace
		// takes it, and the context around it, out of the diff entirely. The row of unchanged
		// lines that now holds the line is where the selection lands.
		pressPath(t.Views().Main(), "t", "d", "w")
		t.Views().Main().
			SelectedLines(
				Contains("⋯ 12 unchanged lines"),
			).
			SelectedLineIdx(27).
			SelectedLineIsVisible()
		// The whole diff can go this way, and then one row says that the lines are unchanged.
		pressPath(t.Views().Main(), "t", "d", "w")
		t.Views().Main().PressEscape()
		t.Views().Files().
			IsFocused().
			SelectNextItem().
			SelectedLine(Contains("file2")).
			Tap(func() { pressPath(t.Views().Files(), "t", "d", "w") })
		t.Views().Main().
			Content(Equals("⋯ 3 unchanged lines"))
	},
})

package main_view

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ClickAFileInADiffStatThatComesFirst = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Jump to a file by clicking its name in the list of a range's page",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	Width:        100,
	Height:       30,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("aaa.txt", "one\n")
		shell.Commit("one")
		// Longer than the view, so that the diff can be scrolled to put aaa.txt at the
		// top.
		shell.CreateFileAndAdd("zzz.txt", strings.Repeat("line\n", 40))
		shell.Commit("two")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("two")).
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			SelectedLines(
				Contains("two"),
				Contains("one"),
			)

		// The range's page opens with the line that names its two ends, then the list of
		// its files. The first file in the list, aaa.txt, is the one clicked here.
		t.Views().Main().
			TopLines(
				Contains("Showing diff for range"),
				Equals(""),
				Contains("2 files changed"),
				Contains("A aaa.txt"),
				Contains("A zzz.txt"),
			).
			Click(2, 3)

		// A click on a line of the list focuses the page, and the file's heading is on
		// screen already, so the page stays where it is.
		t.Views().Main().
			IsFocused().
			TopVisibleLine(Contains("Showing diff for range")).
			SelectedLines(Contains("A aaa.txt ───"))
	},
})

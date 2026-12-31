package main_view

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ClickAFileInADiffStatThatComesFirst = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Jump to a file by clicking its name in the diffstat of a range's diff",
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

		// Below the line lazygit writes to say what the diff is of, the diff opens with
		// the diffstat. The first entry, aaa.txt, is the one clicked here.
		t.Views().Main().
			TopLines(
				Contains("Showing diff for range"),
				Equals(""),
				Contains("aaa.txt"),
				Contains("zzz.txt"),
				Contains("2 files changed"),
			).
			Click(2, 2)

		t.Views().Commits().IsFocused()

		t.Views().Main().
			TopVisibleLine(Contains("diff --git a/aaa.txt b/aaa.txt"))
	},
})

package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var KeepAWrappedLineCoveredAcrossARerender = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A selected row too long for the view still covers all of its lines after a re-render",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        80,
	Height:       20,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		long := strings.Repeat("word ", 40)
		lines := make([]string, 20)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%02d", i+1)
		}
		before := strings.Join(lines[:10], "\n") + "\n"
		after := strings.Join(lines[10:], "\n") + "\n"
		shell.CreateFileAndAdd("file1", before+long+"\n"+after)
		shell.Commit("one")
		shell.UpdateFile("file1", before+"CHANGED "+long+"\n"+after)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)
		// The changed line is far too long for the view, so it is drawn as several screen
		// lines. The cursor moves one screen line at a time, so a step down from the row's
		// first line takes it onto the row's second.
		t.Views().Main().
			IsFocused().
			SelectedViewLineRange(4, 4).
			SelectedLines(
				Contains("- word word"),
			).
			Press(keys.Universal.NextItem).
			SelectedViewLineRange(5, 5).
			SelectedLines(
				Contains("- word word"),
			).
			// The row is still selected, and on the same screen line of it, once the diff is
			// rendered again with the extra line of context.
			Press(keys.Universal.IncreaseContextInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 4"))
			}).
			SelectedViewLineRange(5, 5).
			SelectedLines(
				Contains("- word word"),
			).
			// The change block covers both of its long lines to their ends, before and after
			// another render.
			Press(keys.Main.ToggleSelectHunk).
			SelectedLines(
				Contains("- word word"),
				Contains("+ CHANGED word"),
			).
			SelectedViewLineRange(5, 14).
			Press(keys.Universal.IncreaseContextInDiffView).
			Tap(func() {
				t.ExpectToast(Equals("Changed diff context size to 5"))
			}).
			SelectedLines(
				Contains("- word word"),
				Contains("+ CHANGED word"),
			).
			SelectedViewLineRange(6, 15)
	},
})

package diff

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in view shows a commit as a page of header, file list and each file's diff; } and a click on the list go to a file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "builtin"},
			{Type: "rawGit"},
		}
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		// The harness writes every legacy key out, which leaves this command without its default g h t.
		cfg.GetUserConfig().CommandBindings = map[string]config.CommandBindingPaths{"patch.toggle-selection": {{"g", "h", "t"}}}
	},
	SetupRepo: func(shell *Shell) {
		lines := func(prefix string, count int) string {
			result := make([]string, count)
			for i := range result {
				result[i] = fmt.Sprintf("%s%03d", prefix, i+1)
			}
			return strings.Join(result, "\n") + "\n"
		}
		shell.CreateFileAndAdd("aaa.txt", "start\n")
		shell.CreateFileAndAdd("zzz.txt", lines("z", 100))
		shell.Commit("one")

		// The first file's diff is long, so that the last one is far past what is read at first.
		shell.UpdateFileAndAdd("aaa.txt", "start\n"+lines("a", 300))
		shell.CreateFileAndAdd("bin.dat", "a\x00b")
		shell.CreateFileAndAdd("go.sum", "sum\n")
		shell.UpdateFileAndAdd("zzz.txt", "changed\n"+lines("z", 100)+lines("y", 50))
		shell.Commit("two")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("two"))

		t.Views().Main().
			Title(Equals("Commit")).
			TopLines(
				Equals("two"),
				Contains("CI <CI@example.com>, "),
				Contains("(HEAD -> master)"),
				Equals(""),
				Equals("4 files changed +352 -0"),
				Contains("M aaa.txt"),
				Contains("A bin.dat").Contains("Bin"),
				Contains("A go.sum"),
				Contains("M zzz.txt"),
				Equals(""),
				Contains("M aaa.txt ───"),
			).
			// The list's line for the last file.
			Click(3, 8)

		t.Views().Commits().
			IsFocused()

		t.Views().Main().
			TopVisibleLine(Contains("M zzz.txt ───")).
			Content(Contains("Lock file, not shown: +1 -0")).
			Content(Contains("Binary file")).
			Content(Contains("+ changed"))

		// Another commit and back starts the page afresh, with little of it read.
		t.Views().Commits().
			NavigateToLine(Contains("one"))
		t.Views().Main().Content(Contains("A aaa.txt"))
		t.Views().Commits().
			NavigateToLine(Contains("two")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Content(DoesNotContain("M zzz.txt ───")).
			// Focusing selects the first change, which is in the first file.
			SelectedLines(Contains("+ a001")).
			Press(keys.Main.NextFile).
			SelectedLines(Contains("A bin.dat ───")).
			TopVisibleLine(Contains("A bin.dat ───")).
			Press(keys.Main.NextFile).
			SelectedLines(Contains("A go.sum ───")).
			Press(keys.Main.NextFile).
			SelectedLines(Contains("M zzz.txt ───")).
			Press(keys.Main.PrevFile).
			SelectedLines(Contains("A go.sum ───")).
			Press(keys.Main.PrevFile).
			SelectedLines(Contains("A bin.dat ───")).
			Press(keys.Main.PrevFile).
			SelectedLines(Contains("M aaa.txt ───"))

		// The page is read-only: no line goes into the custom patch from it, and g h says why.
		t.Views().Main().Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.ExpectToast(Contains("can't be added to the custom patch from the commit view"))
	},
})

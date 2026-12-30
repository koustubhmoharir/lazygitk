package diff

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in view shows a commit as a page of header, file list and each file's diff; it is focused on its top line; } and the list go to a file, Escape comes back from the list's jumps, and Text pages and jumps to the end of long content",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       30,
	SetupConfig:  setupCommitViewReviewConfig,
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

		// The first file's diff is long, so that the last one is far past what is read at first,
		// and its own view is longer than what is read of a file at first.
		shell.UpdateFileAndAdd("aaa.txt", "start\n"+lines("a", 900))
		shell.CreateFileAndAdd("bin.dat", "a\x00b")
		shell.CreateFileAndAdd("go.sum", "sum\n")
		shell.UpdateFileAndAdd("zzz.txt", "changed\n"+lines("z", 100)+lines("y", 50))
		shell.Commit("two")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("two"))

		listLine := func(name string) *TextMatcher { return Contains("M " + name).DoesNotContain("─") }

		main := t.Views().Main().
			Title(Equals("Commit")).
			TopLines(
				MatchesRegexp(`^commit [0-9a-f]{40} \(HEAD -> master\)$`),
				Equals("Author: CI <CI@example.com>"),
				MatchesRegexp(`^Date:   .+ \d{2}:\d{2}:\d{2} [+-]\d{4} \(.+ ago\)$`),
				Equals(""),
				Equals("    two"),
				Equals(""),
				Equals("4 files changed +952 -0"),
				Contains("M aaa.txt"),
				Contains("A bin.dat").Contains("Bin"),
				Contains("A go.sum"),
				Contains("M zzz.txt"),
				Equals(""),
				Contains("M aaa.txt ───"),
			).
			// The list's line for the last file, which also focuses the pane.
			Click(3, 10)

		main.IsFocused().
			TopVisibleLine(Contains("M zzz.txt ───")).
			SelectedLines(Contains("M zzz.txt ───")).
			Content(Contains("Lock file, not shown: +1 -0")).
			Content(Contains("Binary file")).
			Content(Contains("+ changed"))
		main.Press(config.Keybinding{"?"})
		t.Views().Menu().Content(Contains("Back to the file list")).PressEscape()
		// Escape goes back to the clicked line, and only then leaves.
		main.PressEscape().
			IsFocused().
			TopVisibleLine(Contains("commit ")).
			SelectedLines(listLine("zzz.txt")).
			PressEscape()
		t.Views().Commits().
			IsFocused()

		// Another commit and back starts the page afresh, with little of it read.
		t.Views().Commits().
			NavigateToLine(Contains("one"))
		main.Content(Contains("A aaa.txt"))
		t.Views().Commits().
			NavigateToLine(Contains("two"))
		main.Content(DoesNotContain("M zzz.txt ───")).
			// Focusing the scrolled page selects its top line.
			ScrollWheelDown()
		t.Views().Commits().
			Press(keys.Universal.FocusMainView)
		main.IsFocused().
			SelectedLines(Contains("Date:   ")).
			PressEscape()

		// Unscrolled, it is the commit line.
		t.Views().Commits().
			NavigateToLine(Contains("one")).
			NavigateToLine(Contains("two")).
			Press(keys.Universal.FocusMainView)

		main.IsFocused().
			SelectedLines(Contains("commit ")).
			Press(config.Keybinding{"}"}).
			SelectedLines(Contains("M aaa.txt ───")).
			Press(config.Keybinding{"}"}).
			SelectedLines(Contains("A bin.dat ───")).
			TopVisibleLine(Contains("A bin.dat ───")).
			Press(config.Keybinding{"}"}).
			SelectedLines(Contains("A go.sum ───")).
			Press(config.Keybinding{"}"}).
			SelectedLines(Contains("M zzz.txt ───")).
			Press(config.Keybinding{"{"}).
			SelectedLines(Contains("A go.sum ───")).
			Press(config.Keybinding{"{"}).
			SelectedLines(Contains("A bin.dat ───")).
			Press(config.Keybinding{"{"}).
			SelectedLines(Contains("M aaa.txt ───"))

		// A click on the list comes back to the clicked line, not to the cursor's. Only the last
		// jump is remembered, and } remembers nothing.
		main.Press(config.Keybinding{"<home>"}).
			NavigateToLine(listLine("aaa.txt")).
			PressEnter().
			SelectedLines(Contains("M aaa.txt ───")).
			Press(config.Keybinding{"<home>"}).
			Click(3, 10).
			SelectedLines(Contains("M zzz.txt ───")).
			Press(config.Keybinding{"{"}).
			PressEscape().
			SelectedLines(listLine("zzz.txt")).
			TopVisibleLine(Contains("commit "))

		// Opening a file and returning keeps the way back. A selection is cleared first.
		main.NavigateToLine(listLine("aaa.txt")).
			PressEnter().
			SelectedLines(Contains("M aaa.txt ───")).
			PressEnter()
		t.Views().CommitFiles().
			SelectedLine(Contains("aaa.txt"))
		main.IsFocused().
			Title(DoesNotContain("Commit")).
			PressEscape()
		main.IsFocused().
			Title(Equals("Commit")).
			SelectedLines(Contains("M aaa.txt ───")).
			Press(keys.Universal.RangeSelectDown).
			PressEscape().
			SelectedLines(Contains("1   1   start").DoesNotContain("───")).
			PressEscape().
			SelectedLines(listLine("aaa.txt"))

		// The page is read-only: no line goes into the custom patch from it, and g h says why.
		main.Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"h"}).Press(config.Keybinding{"t"})
		t.ExpectToast(Contains("can't be added to the custom patch from the commit view"))
		t.Views().Menu().PressEscape().PressEscape()

		// Text pages down past what was read at first, to the end of the page.
		main.IsFocused().
			Press(config.Keybinding{" "}).
			Content(DoesNotContain("M zzz.txt ───"))
		for range 60 {
			main.Press(config.Keybinding{"<pgdown>"})
		}
		main.SelectedLines(Contains("+ y050"))

		// A long file's own view in Text goes to its end too, which isn't read at first.
		main.Press(config.Keybinding{"<home>"}).
			NavigateToLine(listLine("aaa.txt")).
			PressEnter().
			SelectedLines(Contains("M aaa.txt ───")).
			PressEnter()
		main.IsFocused().
			Title(DoesNotContain("Commit")).
			Content(DoesNotContain("+ a900")).
			Press(config.Keybinding{"<c-end>"}).
			SelectedLines(Contains("+ a900"))
	},
})

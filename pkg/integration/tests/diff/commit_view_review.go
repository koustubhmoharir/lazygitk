package diff

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

func setupCommitViewReviewConfig(cfg *config.AppConfig) {
	// The key paths that users have, without which Space has no Text to toggle.
	setupBuiltinEditConfig(cfg)
	cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
		{Type: "builtin"},
		{Type: "rawGit"},
	}
	cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
}

// setupCommitViewReviewRepo makes a commit "two" that changes a line in each of two files, the
// second far enough down to leave lines folded above it, and adds a file that the page folds.
func setupCommitViewReviewRepo(shell *Shell) {
	numbered := make([]string, 20)
	for i := range numbered {
		numbered[i] = fmt.Sprintf("b%02d", i+1)
	}
	second := strings.Join(numbered, "\n") + "\n"
	shell.CreateFileAndAdd("aaa.txt", "a1\na2\na3\n")
	shell.CreateFileAndAdd("bbb.txt", second)
	shell.Commit("one")

	shell.UpdateFileAndAdd("aaa.txt", "a1\nA2\na3\n")
	shell.UpdateFileAndAdd("bbb.txt", strings.Replace(second, "b10", "B10", 1))
	shell.CreateFileAndAdd("go.sum", "sum\n")
	shell.Commit("two")
}

var CommitViewReview = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A commit's page is reviewed in Row and Text, copied from across files, and Enter opens a file that Escape returns from",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       30,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo:    setupCommitViewReviewRepo,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("two")).
			Press(keys.Universal.FocusMainView)

		main := t.Views().Main().
			IsFocused().
			SelectedLines(Contains("commit "))

		// Text, in the second file.
		main.NavigateToLine(Contains("+ B10")).
			Press(config.Keybinding{" "})
		t.Views().Options().Content(Contains("TEXT")).Content(Contains("Open file"))
		main.Press(config.Keybinding{"<home>"}).
			Press(config.Keybinding{"<shift+right>"}).
			Press(config.Keybinding{"<shift+right>"}).
			Press(config.Keybinding{"<shift+right>"}).
			Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("B10"))
		main.Press(config.Keybinding{" "})
		t.Views().Options().Content(Contains("ROW"))

		// A range of rows from the first file into the second.
		main.NavigateToLine(Contains("+ A2"))
		for range 4 {
			main.Press(keys.Universal.RangeSelectDown)
		}
		main.Press(config.Keybinding{"y"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard",
			Contains("+A2\n a3\n\nM bbb.txt ───").Contains("@@"))
		t.Shell().DeleteFile("clipboard")
		main.Press(config.Keybinding{"<c-c>"})
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Contains("+A2\n a3\n\nM bbb.txt ───"))
		main.PressEscape()

		// The message is text of its own.
		main.NavigateToLine(Contains("3 files changed")).
			Press(config.Keybinding{" "}).
			Press(config.Keybinding{"<home>"}).
			Press(config.Keybinding{"<shift+end>"}).
			Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("3 files changed +3 -2"))
		main.Press(config.Keybinding{" "})

		// Enter on a line of the list goes to the file's diff.
		main.NavigateToLine(Contains("M bbb.txt").DoesNotContain("─"))
		t.Views().Options().Content(Contains("Go to diff"))
		main.PressEnter().
			SelectedLines(Contains("M bbb.txt ───"))

		// Enter in a diff opens the file on the same line, and Escape returns to the same row.
		main.NavigateToLine(Contains("+ B10"))
		main.PressEnter()
		t.Views().CommitFiles().
			SelectedLine(Contains("bbb.txt"))
		main.IsFocused().
			Title(DoesNotContain("Commit")).
			SelectedLines(Contains("+ B10")).
			Content(DoesNotContain("aaa.txt")).
			PressEscape()
		t.Views().Commits().
			Content(Contains("two"))
		main.IsFocused().
			Title(Equals("Commit")).
			SelectedLines(Contains("+ B10"))

		// The same in Text, from the old side of a changed line.
		main.NavigateToLine(Contains("- b10")).
			Press(config.Keybinding{" "}).
			PressEnter().
			Title(DoesNotContain("Commit")).
			SelectedLines(Contains("- b10"))
		t.Views().Options().Content(Contains("TEXT")).Content(Contains("Left"))
		main.PressEscape().
			IsFocused().
			Title(Equals("Commit")).
			SelectedLines(Contains("- b10"))
		// The page is as it was left, side included.
		t.Views().Options().Content(Contains("TEXT")).Content(Contains("Right"))
		main.Press(config.Keybinding{" "})

		// A folded file opens at its first change.
		main.NavigateToLine(Contains("Lock file, not shown"))
		main.PressEnter()
		t.Views().CommitFiles().
			SelectedLine(Contains("go.sum"))
		main.IsFocused().
			Title(DoesNotContain("Commit")).
			SelectedLines(Contains("+ sum")).
			PressEscape()
		main.IsFocused().
			Title(Equals("Commit")).
			SelectedLines(Contains("Lock file, not shown")).
			// The jump from the list is still remembered, and goes back to its line first.
			PressEscape().
			SelectedLines(Contains("M bbb.txt").DoesNotContain("─")).
			// Entered from the page no longer, Escape goes on as it did.
			PressEscape()
		t.Views().Commits().
			IsFocused().
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("bbb.txt")).
			PressEnter()
		main.IsFocused().
			PressEscape()
		t.Views().CommitFiles().
			IsFocused().
			PressEscape()

		// t d a is for a file of the focused page.
		wholeFile := func(view *ViewDriver) {
			pressEditPath(t, view, "t", "d", "a")
		}
		crossedOut := Contains("Put the cursor on a file of the focused commit view")
		wholeFile(t.Views().Commits().IsFocused())
		t.ExpectToast(crossedOut)
		t.Views().Menu().PressEscape().PressEscape()
		t.Views().Commits().Press(keys.Universal.FocusMainView)
		wholeFile(main.IsFocused().SelectedLines(Contains("commit ")))
		t.ExpectToast(crossedOut)
		t.Views().Menu().PressEscape().PressEscape()

		// It opens the file on the same line, showing the whole file, and stays on.
		main.IsFocused().
			Content(DoesNotContain("b01")).
			NavigateToLine(Contains("+ B10"))
		wholeFile(main)
		t.ExpectToast(Equals("Showing the whole file"))
		t.Views().CommitFiles().
			SelectedLine(Contains("bbb.txt"))
		main.IsFocused().
			Title(DoesNotContain("Commit")).
			Content(Contains("b01")).
			SelectedLines(Contains("+ B10")).
			PressEscape()
		main.IsFocused().
			Title(Equals("Commit")).
			Content(DoesNotContain("b01")).
			SelectedLines(Contains("+ B10")).
			// On, it is not turned off from here. The list's lines open their files.
			Press(config.Keybinding{"<home>"}).
			NavigateToLine(Contains("M bbb.txt").DoesNotContain("─")).
			Press(config.Keybinding{"~"})
		t.Views().CommitFiles().
			SelectedLine(Contains("bbb.txt"))
		main.IsFocused().
			Title(DoesNotContain("Commit")).
			Content(Contains("b01")).
			PressEscape()
		main.IsFocused().
			Title(Equals("Commit")).
			SelectedLines(Contains("M bbb.txt"))
	},
})

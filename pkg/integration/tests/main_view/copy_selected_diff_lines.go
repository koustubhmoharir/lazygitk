package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// The clipboard is emulated by a file, so that this works on CI too. A copy says so
// with a toast, which the harness wants acknowledged before the next keypress.
func expectClipboard(t *TestDriver, matcher *TextMatcher) {
	defer t.Shell().DeleteFile("clipboard")

	t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
	t.FileSystem().FileContent("clipboard", matcher)
}

var CopySelectedDiffLines = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Copy the selected diff lines from the focused main view",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = true
		// Emulate the clipboard by writing to a file.
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("one")
		shell.UpdateFileAndAdd("file1", "one\nTWO\nthree\n")
		shell.Commit("two")

		shell.UpdateFile("file1", "one\nTWO\nADD1\nADD2\nthree\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("+ ADD1"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("+ ADD1"),
				Contains("+ ADD2"),
			).
			Press(keys.Universal.CopyToClipboard)

		// A selection that is all additions loses its '+' column, ready to be pasted into code.
		expectClipboard(t, Equals("ADD1\nADD2\n"))

		// A selection of lines of the diff that are not all additions or all deletions
		// keeps the columns only where the diff itself has both kinds: here the context
		// and the addition lose theirs.
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("ADD1")).
			Press(keys.Universal.RangeSelectUp).
			Press(keys.Universal.RangeSelectUp).
			SelectedLines(
				Contains(" one"),
				Contains(" TWO"),
				Contains("+ ADD1"),
			).
			Press(keys.Universal.CopyToClipboard)

		expectClipboard(t, Equals("one\nTWO\nADD1\n"))

		// A commit's diff is copied the same way, through the page that produced it. Its
		// removed and added lines are both in the selection, so the columns stay: what
		// comes out is the diff itself.
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("two")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("- two")).
			SelectedLines(
				Contains("- two"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- two"),
				Contains("+ TWO"),
			).
			Press(keys.Universal.CopyToClipboard)

		expectClipboard(t, Equals("-two\n+TWO\n"))

		// What the page shows above the diff is part of no file's diff, the commit's message
		// among it, so a selection of those rows is copied as it stands on screen.
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("    two")).
			Press(keys.Universal.CopyToClipboard)

		expectClipboard(t, Equals("    two\n"))

		// A selection from there into the diff takes the page's rows down to the diff, and
		// the diff's own lines from there on.
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("    two"))
		for range 7 {
			t.Views().Main().Press(keys.Universal.RangeSelectDown)
		}
		t.Views().Main().
			SelectedLines(
				Contains("    two"),
				Equals(""),
				Contains("1 file changed +1 -1"),
				Contains("M file1  +1 -1"),
				Equals(""),
				Contains("M file1 ───"),
				Contains("1 1   one"),
				Contains("2   - two"),
			).
			Press(keys.Universal.CopyToClipboard)

		// The rows above the diff are copied as they stand, the heading of the file among
		// them. The diff's lines keep their columns, since the heading is not a line of
		// code.
		expectClipboard(t, MatchesRegexp(
			`\A {4}two\n\n1 file changed \+1 -1\nM file1  \+1 -1 \+-\n\nM file1 ─+\n one\n-two\n\z`))

		// The custom patch pane is a diff too, of the patch's own lines. The lines go into
		// the patch from a file's diff of the commit, since the page is read-only.
		t.Views().Main().
			PressEscape()
		t.Views().Commits().
			Focus().
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			PressEnter()
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("- two")).
			Press(keys.Universal.RangeSelectDown).
			PressTogglePatchLines().
			Press(keys.Universal.TogglePanel)

		// The patch pane shows the patch's own lines, with no column for the sign's space.
		t.Views().Secondary().
			IsFocused().
			SelectedLines(
				Contains("-two"),
				Contains("+TWO"),
			).
			Press(keys.Universal.CopyToClipboard)

		expectClipboard(t, Equals("-two\n+TWO\n"))
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffCommitFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in view draws one changed file of a commit; t d a shows the whole file, ] moves by hunk, and a folder shows a page of its files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "rawGit"},
			{Type: "builtin"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nline 10\n"+
			"line 11\nline 12\nline 13\nline 14\nline 15\nline 16\nline 17\nline 18\nline 19\nline 20\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", "line 1\nline 2\nline 3\nline 4\nline 5\nline 6\nline 7\nline 8\nline 9\nchanged ten\n"+
			"line 11\nline 12\nline 13\nline 14\nline 15\nline 16\nline 17\nline 18\nline 19\nline 20\n")
		shell.CreateFileAndAdd("dir/other.txt", "other\n")
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second").IsSelected(),
				Contains("first"),
			).
			PressEnter()

		// The built-in view is the second renderer, so one press of t d n reaches it from git's diff.
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			Press(keys.Universal.CycleDiffRenderers)
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))

		// The unchanged lines away from the change are folded, and the change shows both its lines.
		t.Views().Main().
			Title(Contains(" vs ")).
			Content(Contains("⋯ 6 unchanged lines")).
			Content(Contains("⋯ 7 unchanged lines")).
			Content(Contains("line 10")).
			Content(Contains("changed ten"))

		// t d a shows the whole file, with no fold.
		t.Views().CommitFiles().
			Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"a"})
		t.ExpectToast(Equals("Showing the whole file"))
		t.Views().Main().
			Content(DoesNotContain("unchanged lines")).
			Content(Contains("line 20"))

		// Focusing the view and pressing ] selects the change's first row, the removed line.
		t.Views().CommitFiles().PressEnter()
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"]"}).
			SelectedLine(Contains("- line 10"))

			// Both sides are read-only. In inline view F6 follows the paired row.
		t.Views().Main().Press(config.Keybinding{"<f6>"}).SelectedLine(Contains("- line 10"))
		t.Views().Options().Content(Contains("Left"))
		t.Views().Main().Press(config.Keybinding{"<f6>"}).SelectedLine(Contains("+ changed ten"))
		t.Views().Options().Content(Contains("Right"))
		// A folder is not one file: it shows a page of its files, with the change of each.
		t.Views().Main().PressEscape()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("dir")).
			Tap(func() {
				t.Views().Main().
					Content(Contains("1 file changed +1 -0")).
					Content(Contains("1 + other"))
			})

		// The full listing (v f) shows a changed file's contents, not its diff, whichever
		// renderer is selected.
		t.Views().Commits().
			Focus().
			Press(config.Keybinding{"v"})
		t.ExpectPopup().Menu().Title(Equals("v"))
		t.Views().Menu().Press(config.Keybinding{"f"})
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("notes.txt"))
		t.Views().Main().
			Title(Equals("File content")).
			Content(Contains("line 20")).
			Content(Contains("changed ten")).
			Content(DoesNotContain("unchanged lines"))
	},
})

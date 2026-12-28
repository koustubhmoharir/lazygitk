package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitViewMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in view's page of a merge compares it with its first parent; Reflog shows the same page",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "builtin"},
			{Type: "rawGit"},
		}
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf %s {{text}} > clipboard"
		cfg.GetUserConfig().OS.EditAtLine = "echo {{filename}}:{{line}} > edit"
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n")
		shell.Commit("base")
		shell.NewBranch("side")
		shell.CreateFileAndAdd("from-side.txt", "from the side\n")
		shell.Commit("on side")
		shell.Checkout("master")
		shell.CreateFileAndAdd("from-master.txt", "from master\n")
		shell.Commit("on master")
		shell.Merge("side")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("Merge branch 'side'"))

		t.Views().Main().
			Title(Equals("Commit")).
			// A merge names its parents.
			TopLines(
				MatchesRegexp(`^commit [0-9a-f]{40}`),
				MatchesRegexp(`^Merge: [0-9a-f]{8} [0-9a-f]{8}$`),
				Equals("Author: CI <CI@example.com>"),
				Contains("Date:   "),
				Equals(""),
				Equals("    Merge branch 'side'"),
			).
			Content(Contains("1 file changed +1 -0")).
			Content(Contains("A from-side.txt ───")).
			Content(Contains("+ from the side")).
			Content(DoesNotContain("from-master.txt"))

		// The page's rows say which line each is, so they can be copied and edited.
		t.Views().Commits().
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			SelectedLines(Contains("commit ")).
			NavigateToLine(Contains("+ from the side")).
			Press(keys.Universal.CopyToClipboard).
			Tap(func() {
				t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
				t.FileSystem().FileContent("clipboard", Contains("from the side"))
			}).
			Press(keys.Universal.Edit).
			Tap(func() {
				t.FileSystem().FileContent("edit", Contains("from-side.txt:1"))
			}).
			PressEscape()

		// A range has a page too, which names its ends.
		t.Views().Commits().
			Press(keys.Universal.RangeSelectDown)
		t.Views().Main().
			Title(Equals("Commit")).
			Content(Contains("Showing diff for range")).
			Content(Contains("changed"))

		t.Views().ReflogCommits().
			Focus()

		t.Views().Main().
			Title(Equals("Commit")).
			Content(Contains("A from-side.txt ───"))

		// The next renderer is git's, which shows its patch.
		t.Views().ReflogCommits().
			Press(keys.Universal.CycleDiffRenderers)
		t.ExpectToast(Equals("Diff renderer: (default) (2 of 2)"))

		t.Views().Main().
			Title(Equals("Reflog Entry")).
			Content(Contains("Merge:"))
	},
})

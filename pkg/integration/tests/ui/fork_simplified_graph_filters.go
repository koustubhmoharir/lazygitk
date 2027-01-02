package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphFilters = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "The simplified graph works with w a and w b; a path filter draws every commit and refuses w s with the reason",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "root", "p1", "p2", "p3")
		shell.NewBranch("other")
		commitEach(shell, "o1", "o2", "other-tip")
		shell.Checkout("master")
		commitEach(shell, "m1", "m2", "head")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		esc := config.Keybinding{"<esc>"}

		commits := t.Views().Commits().Focus()
		pressPrefixed(t, commits, "w", "s")
		// p3 is the branch point, so p1 and p2 make one row.
		commits.LineCount(EqualsInt(7)).ContainsLines(Contains("p3"), Contains("2 commits"), Contains("root"))

		// w a: head and its ancestors. Without other, p3 is no longer a branch point.
		commits.NavigateToLine(Contains("head"))
		pressPrefixed(t, commits, "w", "a")
		commits.Lines(Contains("head"), Contains("5 commits"), Contains("root"))
		expectGitSubjects(t, "HEAD", "head\nm2\nm1\np3\np2\np1\nroot\n")
		commits.Press(esc)
		commits.LineCount(EqualsInt(7))

		// w b: the branch and its ancestors.
		commits.NavigateToLine(Contains("other-tip"))
		pressPrefixed(t, commits, "w", "b")
		commits.Lines(Contains("other-tip"), Contains("5 commits"), Contains("root"))
		expectGitSubjects(t, "other", "other-tip\no2\no1\np3\np2\np1\nroot\n")
		commits.Press(esc)
		commits.LineCount(EqualsInt(7))

		// A path filter shows each commit, and w s says why it is not available.
		pressPrefixed(t, commits, "w", "p")
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("p1.txt").Confirm()
		commits.IsFocused().Lines(Contains("p1"))
		pressPrefixed(t, commits, "w", "s")
		t.ExpectToast(Equals("Disabled: A log filtered by message, text, path or author has no graph"))
		t.Views().Menu().Press(esc)
		commits.IsFocused().Lines(Contains("p1"))

		// The cursor goes to the commit it is on, which expands its row.
		pressPrefixed(t, commits, "w", "c")
		commits.SelectedLine(Contains("p1")).Press(config.Keybinding{"<left>"})
		commits.LineCount(EqualsInt(7))
	},
})

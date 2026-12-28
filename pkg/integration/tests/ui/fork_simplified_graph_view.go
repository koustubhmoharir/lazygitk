package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphView = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "w s shows each sequence of uninteresting commits as one row with its count, keeping branch tips, a tag, a merge and a branch point; again shows all, and the cursor stays on its commit",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "root", "one", "two", "three", "tagged")
		shell.CreateLightweightTag("v1", "HEAD")
		commitEach(shell, "fork-point")
		shell.NewBranch("side")
		commitEach(shell, "side-one", "side-two", "side-tip")
		shell.Checkout("master")
		commitEach(shell, "main-one", "main-two")
		shell.RunCommand([]string{"git", "merge", "--no-ff", "-m", "merged", "side"})
		commitEach(shell, "top-one", "top-two", "head")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()
		commits.LineCount(EqualsInt(15))
		t.Shell().RunShellCommand("git rev-list --count --all > .git/test-count")
		t.FileSystem().FileContent(".git/test-count", Equals("15\n"))

		commits.NavigateToLine(Contains(" two"))
		pressPrefixed(t, commits, "w", "s")

		// head, the merge, side's tip, the fork point, the tag and the root keep their
		// rows; the others are counted: 2 + 2 + 2 + 3 commits in four rows.
		commits.Lines(
			Contains("head"),
			Contains("2 commits"),
			Contains("merged"),
			Contains("side-tip"),
			Contains("2 commits"),
			Contains("2 commits"),
			Contains("fork-point"),
			Contains("tagged"),
			Contains("3 commits").IsSelected(),
			Contains("root"),
		)

		// Off again, the cursor is on the commit that it was on, not the row's newest.
		pressPrefixed(t, commits, "w", "s")
		commits.LineCount(EqualsInt(15)).SelectedLine(Contains(" two"))

		// A commit with a row of its own keeps the cursor both ways.
		commits.NavigateToLine(Contains("tagged"))
		pressPrefixed(t, commits, "w", "s")
		commits.LineCount(EqualsInt(10)).SelectedLine(Contains("tagged"))
		pressPrefixed(t, commits, "w", "s")
		commits.LineCount(EqualsInt(15)).SelectedLine(Contains("tagged"))
	},
})

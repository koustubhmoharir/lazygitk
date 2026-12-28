package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphCombine = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "g c on a Shift range that includes a collapsed row combines all of its commits",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "root", "below")
		shell.CreateLightweightTag("v1", "HEAD")
		commitEach(shell, "c1", "c2", "c3", "head")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()
		pressPrefixed(t, commits, "w", "s")
		commits.Lines(Contains("head"), Contains("3 commits"), Contains("below"), Contains("root"))

		var selected []string
		for _, revision := range []string{"HEAD", "HEAD~1", "HEAD~2", "HEAD~3"} {
			selected = append(selected, t.Git().GetCommitHash(revision))
		}

		// From head down over the row: four commits.
		commits.NavigateToLine(Contains("head")).Press(config.Keybinding{"J"})
		commits.ExplicitSelection(Contains("head"), Contains("3 commits"))
		pressPrefixed(t, commits, "g", "c")

		review := t.ExpectPopup().Confirmation().Title(Equals("Review commit combination"))
		for _, hash := range selected {
			review.Content(Contains(hash))
		}
		review.Confirm()
		t.ExpectPopup().CommitMessagePanel().InitialText(Equals("c1")).Confirm()

		commits.TopLines(Contains("c1"), Contains("below"), Contains("root"))
		expectGitSubjects(t, "HEAD", "c1\nbelow\nroot\n")
		t.Shell().RunCommand([]string{"git", "show", "--format=", "--name-only", "--output=.git/test-files", "HEAD"})
		t.FileSystem().FileContent(".git/test-files", Equals("c1.txt\nc2.txt\nc3.txt\nhead.txt\n"))
	},
})

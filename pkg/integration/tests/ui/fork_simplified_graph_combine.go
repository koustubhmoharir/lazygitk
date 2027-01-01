package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

var ForkSimplifiedGraphCombine = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "g c on a Shift range that includes a collapsed row combines all of its commits",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "root", "below")
		shell.CreateLightweightTag("v1", "HEAD")
		commitEach(shell, "k1", "k2", "k3", "head")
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

		review := t.ExpectPopup().Confirmation().Title(Equals("Combine commits"))
		for _, hash := range selected {
			review.Content(Contains(utils.ShortHash(hash)))
		}
		review.Confirm()
		t.ExpectPopup().CommitMessagePanel().InitialText(Equals("k1")).Confirm()

		commits.TopLines(Contains("k1"), Contains("below"), Contains("root"))
		expectGitSubjects(t, "HEAD", "k1\nbelow\nroot\n")
		t.Shell().RunCommand([]string{"git", "show", "--format=", "--name-only", "--output=.git/test-files", "HEAD"})
		t.FileSystem().FileContent(".git/test-files", Equals("head.txt\nk1.txt\nk2.txt\nk3.txt\n"))
	},
})

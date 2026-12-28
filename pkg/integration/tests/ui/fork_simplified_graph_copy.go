package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphCopy = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Space on a collapsed row of another branch and c p pastes exactly its commits, oldest first",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "base")
		shell.NewBranch("src")
		commitEach(shell, "s1", "s2", "s3", "src-tip")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()
		pressPrefixed(t, commits, "w", "s")
		commits.Lines(Contains("src-tip"), Contains("3 commits"), Contains("base"))

		commits.NavigateToLine(Contains("3 commits")).Press(config.Keybinding{"<space>"})
		commits.ExplicitSelection(Contains("3 commits")).Subtitle(Equals("3 selected"))

		pressPrefixed(t, commits, "c", "p")
		t.ExpectPopup().Confirmation().
			Title(Equals("Cherry-pick")).
			Content(MatchesRegexp(`(?s)1\. \S+ s1.*2\. \S+ s2.*3\. \S+ s3`).DoesNotContain("src-tip")).
			Confirm()

		commits.TopLines(Contains("s3"))
		commits.ExplicitSelection()
		expectGitSubjects(t, "master", "s3\ns2\ns1\nbase\n")
		expectGitSubjects(t, "src", "src-tip\ns3\ns2\ns1\nbase\n")
	},
})

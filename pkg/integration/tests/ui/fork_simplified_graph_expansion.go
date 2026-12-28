package ui

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphExpansion = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "An expanded sequence stays expanded when a reword rewrites it; # and search go to commits that collapsed rows hide, expanding them, and search counts them",
	SetupConfig: func(appConfig *config.AppConfig) {
		setupSimplifiedGraphConfig(appConfig)
		// The branch between the two sequences moves with the reword, and so stays there.
		appConfig.GetUserConfig().Git.Log.ShowGraph = "always"
	},
	SetupRepo: func(shell *Shell) {
		// The expanded rows are followed by author date across the reword, so each
		// commit has its own.
		day := 0
		commit := func(subjects ...string) {
			for _, subject := range subjects {
				day++
				shell.EmptyCommitWithDate(subject, fmt.Sprintf("2001-01-%02d 12:00:00 +0000", day))
			}
		}
		commit("base", "apple one", "apple two", "plain three", "middle")
		shell.NewBranch("mid").Checkout("master")
		commit("apple four", "plain five", "plain six", "head")
		shell.SetConfig("rebase.updateRefs", "true")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		right := config.Keybinding{"<right>"}
		left := config.Keybinding{"<left>"}
		down := config.Keybinding{"j"}

		commits := t.Views().Commits().Focus()
		pressPrefixed(t, commits, "w", "s")
		collapsed := []*TextMatcher{
			Contains("head"), Contains("3 commits"), Contains("middle"), Contains("3 commits"), Contains("base"),
		}
		commits.Lines(collapsed...)

		// Expand the older sequence and reword inside it.
		commits.NavigateToLine(Contains("middle")).Press(down).Press(right)
		commits.LineCount(EqualsInt(7))
		commits.NavigateToLine(Contains("apple two")).Press(config.Keybinding{"<f2>"})
		t.ExpectPopup().CommitMessagePanel().InitialText(Equals("apple two")).
			Clear().Type("apple 2").Confirm()

		// The rewritten commits are still expanded, and the other sequence is not.
		commits.Lines(
			Contains("head"),
			Contains("3 commits"),
			Contains("middle"),
			Contains("plain three"),
			Contains("apple 2"),
			Contains("apple one"),
			Contains("base"),
		)
		expectGitSubjects(t, "HEAD", "head\nplain six\nplain five\napple four\nmiddle\nplain three\napple 2\napple one\nbase\n")

		commits.NavigateToLine(Contains("apple 2")).Press(left)
		commits.Lines(collapsed...)

		// # goes to a hidden commit and expands its row only.
		commits.Press(config.Keybinding{"#"})
		t.ExpectPopup().Prompt().
			Title(Equals("Go to branch, tag or commit")).
			Type(t.Git().GetCommitHash("HEAD~2")).
			Confirm()
		commits.IsFocused().
			SelectedLine(Contains("plain five")).
			LineCount(EqualsInt(7))
		commits.Press(left)
		commits.Lines(collapsed...)

		// Search counts the hidden matches of both rows: apple four in the newer one,
		// apple 2 and apple one in the older.
		commits.NavigateToLine(Contains("head"))
		commits.FilterOrSearch("apple").SelectedLine(Contains("apple four"))
		t.Views().Search().Content(Contains("matches for 'apple' (1 of 3)"))
		commits.LineCount(EqualsInt(7))
		commits.Press(config.Keybinding{"<f3>"}).SelectedLine(Contains("apple 2"))
		t.Views().Search().Content(Contains("matches for 'apple' (2 of 3)"))
		commits.LineCount(EqualsInt(9))
		commits.Press(config.Keybinding{"<f3>"}).SelectedLine(Contains("apple one"))
		t.Views().Search().Content(Contains("matches for 'apple' (3 of 3)"))
	},
})

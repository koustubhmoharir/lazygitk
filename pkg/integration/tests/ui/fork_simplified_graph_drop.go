package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkSimplifiedGraphDrop = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Drop with the cursor on a collapsed row says how many commits it drops and drops exactly those; reword is not available on the row",
	SetupConfig: setupSimplifiedGraphConfig,
	SetupRepo: func(shell *Shell) {
		commitEach(shell, "root", "below")
		shell.CreateLightweightTag("v1", "HEAD")
		commitEach(shell, "d1", "d2", "d3", "head")
		// The tag stays on a commit below the dropped ones, so nothing keeps them listed.
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		f2 := config.Keybinding{"<f2>"}

		commits := t.Views().Commits().Focus()
		pressPrefixed(t, commits, "w", "s")
		commits.Lines(Contains("head"), Contains("3 commits"), Contains("below"), Contains("root"))

		// Reword opens its prompt on a commit, and does nothing on a row.
		commits.NavigateToLine(Contains("head")).Press(f2)
		t.ExpectPopup().CommitMessagePanel().InitialText(Equals("head")).Cancel()
		commits.NavigateToLine(Contains("3 commits")).Press(f2)
		commits.IsFocused()
		t.Views().CommitMessage().IsInvisible()
		t.Views().Confirmation().IsInvisible()
		expectGitSubjects(t, "HEAD", "head\nd3\nd2\nd1\nbelow\nroot\n")

		commits.Press(config.Keybinding{"<delete>"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Drop commit")).
			Content(Contains("drop the 3 selected commits")).
			Confirm()

		commits.Lines(Contains("head"), Contains("below"), Contains("root"))
		expectGitSubjects(t, "HEAD", "head\nbelow\nroot\n")
		t.FileSystem().PathNotPresent("d1.txt").PathNotPresent("d2.txt").PathNotPresent("d3.txt")
	},
})

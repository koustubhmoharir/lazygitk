package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkMergeReviewNoCommitsAfter = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Compare a merge with no commits after it: the prompt has no suggestions, and typed text still picks the commit",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo:   shared.CreateMergeCommit,
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		merge := t.Git().GetCommitHash("HEAD")
		press := func(keys ...string) {
			for _, k := range keys {
				t.GlobalPress(config.Keybinding{k})
			}
		}

		t.Views().Commits().Focus()
		press("d", "m", "c")
		t.ExpectPopup().Prompt().Title(Equals("Compare the merge with commit:")).
			Type(merge[:8]).Confirm()
		t.Views().Suggestions().LineCount(EqualsInt(0))
		t.Views().CommitFiles().IsFocused().TopLines(
			Contains("J  "),
			Contains("K  "),
			Contains("file"),
		)

		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).
			Content(Contains("This closes the review of " + merge[:8])).Confirm()
		t.Views().Commits().IsFocused()
	},
})

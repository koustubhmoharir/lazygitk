package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkMergeReviewCompareCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Compare a merge with a commit picked from the commits after it, narrowing the list as the text changes",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo:   shared.CreateMergeCommit,
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.Shell().EmptyCommit("First after").EmptyCommit("Second after").EmptyCommit("Third after")
		merge := t.Git().GetCommitHash("HEAD~3")
		first := t.Git().GetCommitHash("HEAD~2")
		second := t.Git().GetCommitHash("HEAD~1")
		third := t.Git().GetCommitHash("HEAD")
		press := func(keys ...string) {
			for _, k := range keys {
				t.GlobalPress(config.Keybinding{k})
			}
		}

		t.Views().Commits().Focus()
		press("d", "m")
		t.ExpectPopup().Menu().Title(Equals("Compare the merge with"))
		press("c")
		// The commits made after the merge, oldest first. The merge itself is not listed.
		t.ExpectPopup().Prompt().Title(Equals("Compare the merge with commit:")).
			SuggestionLines(
				Contains(first[:8]+"  First after"),
				Contains(second[:8]+"  Second after"),
				Contains(third[:8]+"  Third after"),
			)

		// Text narrows the list by the subject, ignoring case, and keeps the order.
		t.ExpectPopup().Prompt().Type("AFTER")
		t.Views().Suggestions().LineCount(EqualsInt(3))
		t.ExpectPopup().Prompt().Type("x")
		t.Views().Suggestions().LineCount(EqualsInt(0))
		t.ExpectPopup().Prompt().Clear().Type("second")
		t.Views().Suggestions().LineCount(EqualsInt(1)).
			Lines(Contains(second[:8] + "  Second after"))

		// Part of a hash narrows it too.
		t.ExpectPopup().Prompt().Clear().Type(third[:7])
		t.Views().Suggestions().LineCount(EqualsInt(1)).
			Lines(Contains(third[:8] + "  Third after"))

		// Picking a suggestion compares the merge with that commit, which becomes Final.
		t.ExpectPopup().Prompt().Clear().Type("second").ConfirmSuggestion(Contains("Second after"))
		t.Views().CommitFiles().IsFocused().TopLines(
			Contains("J  "),
			Contains("K  "),
			Contains("F  "+second[:8]+"  Second after"),
			Contains("file"),
		)

		// Leaving asks about the merge by its hash and subject.
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).
			Content(Contains("This closes the review of " + merge[:8] + " Merge branch")).Confirm()
		t.Views().Commits().IsFocused()

		// A branch or tag can be typed, and a name that is neither is refused.
		t.Shell().RunCommand([]string{"git", "tag", "v1", first})
		press("d", "m", "c")
		t.ExpectPopup().Prompt().Title(Equals("Compare the merge with commit:")).Type("nothing").Confirm()
		t.ExpectPopup().Alert().Title(Equals("Error")).
			Content(Equals(`"nothing" is not a commit, branch or tag in this repository.`)).Confirm()
		press("d", "m", "c")
		t.ExpectPopup().Prompt().Title(Equals("Compare the merge with commit:")).Type("v1").Confirm()
		t.Views().CommitFiles().IsFocused().ContainsLines(Contains("F  " + first[:8] + "  First after"))
	},
})

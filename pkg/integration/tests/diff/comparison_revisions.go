package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ComparisonRevisions = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Review and swap two selected revisions before opening their comparison",
	SetupConfig: setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "first\n")
		shell.Commit("first subject")
		shell.UpdateFileAndAdd("notes.txt", "second\n")
		shell.Commit("second subject")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		second := t.Git().GetCommitHash("HEAD")
		first := t.Git().GetCommitHash("HEAD~1")
		t.Views().Commits().Focus().NavigateToLine(Contains("second subject")).Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("Compare " + second[:8] + " with:")).Type(first[:7]).Confirm()
		t.ExpectPopup().Menu().Title(Equals("Compare revisions"))
		// The ancestor starts on the left, and the descendant on the right.
		t.Views().Menu().Content(MatchesRegexp(`Left: [^\n]*first subject`).Contains("second subject"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("Compare revisions"))
		t.Views().Menu().Content(MatchesRegexp(`Left: [^\n]*second subject`).Contains("first subject"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.Views().Menu().Content(MatchesRegexp(`Left: [^\n]*first subject`).Contains("second subject"))
		t.Views().Menu().PressEnter()
		t.Views().CommitFiles().IsFocused().NavigateToLine(Contains("notes.txt"))
		t.Views().Main().Content(Contains("first")).Content(Contains("second"))
		t.Views().CommitFiles().Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"r"})
		t.Views().CommitFiles().Title(Contains(second[:8] + " vs " + first[:8])).PressEnter()
		t.Views().Main().IsFocused().Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"r"})
		t.Views().CommitFiles().Title(Contains(first[:8] + " vs " + second[:8]))
		// Going back to the list doesn't ask.
		t.Views().Main().PressEscape()
		t.Views().CommitFiles().IsFocused().Press(config.Keybinding{"g"})
		t.GlobalPress(config.Keybinding{"v"})
		t.GlobalPress(config.Keybinding{"f"})
		t.ExpectPopup().Menu().Title(Equals("Restore the files from which side?"))
		t.Views().Menu().Press(config.Keybinding{"l"})
		t.ExpectPopup().Confirmation().Title(Contains("Restore")).Content(Contains("first subject").Contains("notes.txt")).Confirm()
		t.FileSystem().FileContent("notes.txt", Equals("first\n"))
		pressEditPath(t, t.Views().CommitFiles().IsFocused(), "g", "v", "f")
		t.ExpectPopup().Menu().Title(Equals("Restore the files from which side?"))
		t.Views().Menu().Press(config.Keybinding{"r"})
		t.ExpectPopup().Confirmation().Title(Contains("Restore")).Content(Contains("second subject")).Confirm()
		t.FileSystem().FileContent("notes.txt", Equals("second\n"))
		// Leaving the list is confirmed. A second Escape cancels the question.
		sides := "This closes the comparison of " + first[:8] + " with " + second[:8] + "."
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals(sides)).Cancel()
		t.Views().CommitFiles().IsFocused().Title(Contains(first[:8] + " vs " + second[:8])).PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals(sides)).Confirm()
		t.Views().Commits().IsFocused().NavigateToLine(Contains("second subject")).PressEnter()
		pressEditPath(t, t.Views().CommitFiles().IsFocused().NavigateToLine(Contains("notes.txt")), "d", "p")
		t.Views().Main().IsFocused().Content(Contains("first")).Content(Contains("second")).PressEscape()
		// A comparison opened on a single file has no list, so leaving its diff is confirmed.
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals(sides)).Cancel()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals(sides)).Confirm()
		t.Views().CommitFiles().IsFocused().Content(Contains("notes.txt")).PressEscape()
		t.Views().Commits().IsFocused()
	},
})

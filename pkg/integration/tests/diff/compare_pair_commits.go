package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ComparePairCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "d d on commits: a Shift range and two commits picked with Space open at once, the older on the left; one commit is refused; d b on a commit the current branch contains is refused",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base subject")
		shell.CreateFileAndAdd("one.txt", "one\n").Commit("m1 subject")
		shell.CreateFileAndAdd("two.txt", "two\n").Commit("m2 subject")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		base := t.Git().GetCommitHash("HEAD~2")
		m1 := t.Git().GetCommitHash("HEAD~1")
		m2 := t.Git().GetCommitHash("HEAD")
		commits := t.Views().Commits().Focus()
		d := config.Keybinding{"d"}
		down := config.Keybinding{"j"}
		shiftDown := config.Keybinding{"<s-down>"}

		// A single commit cannot be compared with itself: d d says what to select.
		// A disabled row of the d menu says why, and the menu stays open until Escape.
		commits.NavigateToLine(Contains("m2 subject")).Press(d)
		t.GlobalPress(config.Keybinding{"d"})
		t.ExpectToast(Equals("Disabled: Select two commits with Space, or a range with Shift, to compare them."))
		t.ExpectPopup().Menu().Title(Equals("d")).Cancel()
		commits.IsFocused()

		// A Shift range of two commits: the older, m1, is on the left.
		commits.NavigateToLine(Contains("m2 subject")).Press(shiftDown)
		commits.Press(d)
		t.GlobalPress(config.Keybinding{"d"})
		t.Views().CommitFiles().IsFocused().Title(Contains(m1[:8] + " vs " + m2[:8]))
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of " + m1[:8] + " with " + m2[:8] + ".")).Confirm()
		commits.IsFocused().Press(config.Keybinding{"<esc>"})

		// Two commits picked with Space: base is older than m2, so it is on the left.
		commits.NavigateToLine(Contains("m2 subject")).Press(config.Keybinding{"<space>"})
		commits.Press(down).Press(down).Press(config.Keybinding{"<space>"})
		commits.ExplicitSelection(Contains("m2 subject"), Contains("base subject"))
		commits.Press(d)
		t.GlobalPress(config.Keybinding{"d"})
		t.Views().CommitFiles().IsFocused().Title(Contains(base[:8] + " vs " + m2[:8]))
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of " + base[:8] + " with " + m2[:8] + ".")).Confirm()
		commits.IsFocused().Press(config.Keybinding{"<esc>"})

		// master contains m1, so there is nothing of its own to compare since it split.
		commits.NavigateToLine(Contains("m1 subject")).Press(d)
		t.GlobalPress(config.Keybinding{"b"})
		t.ExpectPopup().Alert().Title(Equals("Error")).Content(Equals("The current branch, master, already contains " + m1[:8] + ", so it has no changes of its own.")).Confirm()
	},
})

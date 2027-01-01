package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CompareRefsSinceSplit = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "d w and d b on branches: the branch against the working files, its changes since it split from the current branch, and the refusals of d b",
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
		appConfig.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("base.txt", "base\n").Commit("base")
		shell.NewBranchFrom("old", "master")
		shell.NewBranchFrom("feature", "master").CreateFileAndAdd("feature.txt", "feature\n").Commit("feature commit")
		shell.Checkout("master")
		shell.CreateFileAndAdd("master.txt", "master\n").Commit("master commit")
		shell.RunCommand([]string{"git", "checkout", "-q", "--orphan", "island"})
		shell.CreateFileAndAdd("island.txt", "island\n").Commit("island commit")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		old := t.Git().GetCommitHash("old")
		branches := t.Views().Branches().Focus()
		d := config.Keybinding{"d"}
		w := config.Keybinding{"w"}
		b := config.Keybinding{"b"}

		// d w compares the branch with the working files, on the left.
		branches.NavigateToLine(Contains("feature")).Press(d)
		t.GlobalPress(w)
		t.Views().CommitFiles().IsFocused().Title(Contains("feature vs Work"))
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of feature with Work.")).Confirm()
		branches.IsFocused()

		// d b compares the changes since the branch split from master: from their common base to the branch.
		branches.NavigateToLine(Contains("feature")).Press(d)
		t.GlobalPress(b)
		t.Views().CommitFiles().IsFocused().Title(Contains("feature since it split from master"))
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of " + old[:8] + " with feature.")).Confirm()
		branches.IsFocused()

		// The current branch has no changes since it split from itself.
		branches.NavigateToLine(Contains("master")).Press(d)
		t.GlobalPress(b)
		t.ExpectPopup().Alert().Title(Equals("Error")).Content(Equals("master is the current branch. Select another one to see its changes since they split.")).Confirm()

		// A branch that master already contains has no changes of its own.
		branches.NavigateToLine(Contains("old")).Press(d)
		t.GlobalPress(b)
		t.ExpectPopup().Alert().Title(Equals("Error")).Content(Equals("The current branch, master, already contains old, so it has no changes of its own.")).Confirm()

		// A branch without common history with master has no base to compare from.
		branches.NavigateToLine(Contains("island")).Press(d)
		t.GlobalPress(b)
		t.ExpectPopup().Alert().Title(Equals("Error")).Content(Equals("island and the current branch, master, have no common history.")).Confirm()

		// The row of a detached HEAD is compared as its commit.
		hash := t.Git().GetCommitHash("master")
		t.Shell().RunCommand([]string{"git", "checkout", "-q", "--detach", "master"})
		branches.Press(config.Keybinding{"<f5>"}).NavigateToLine(Contains("HEAD detached")).Press(d)
		t.GlobalPress(w)
		t.Views().CommitFiles().IsFocused().Title(Contains(hash[:8] + " vs Work"))
	},
})

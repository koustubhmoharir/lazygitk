package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var FastForwardCommitTip = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Fast-forward a selected branch at a shared commit tip",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.NewBranch("feature")
		shell.EmptyCommit("incoming")
		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("feature", "origin/feature")
		shell.HardReset("HEAD~1")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		head := t.Git().GetCommitHash("HEAD")
		target := t.Git().GetCommitHash("refs/remotes/origin/feature")
		t.Views().Commits().Focus().NavigateToLine(Contains("one")).Press(config.Keybinding{"b"})
		t.GlobalPress(config.Keybinding{"f"})
		t.ExpectPopup().Menu().Title(Equals("Which of the branches at this commit?")).Select(Contains("feature")).Confirm()
		t.Views().Branches().EventuallyContent(Contains("feature ✓"))
		t.Views().Commits().IsFocused()
		if t.Git().GetCommitHash("refs/heads/feature") != target {
			t.Fail("feature did not move to its upstream")
		}
		if t.Git().GetCommitHash("refs/heads/master") != head || t.Git().GetCommitHash("HEAD") != head {
			t.Fail("master or HEAD changed")
		}
	},
})

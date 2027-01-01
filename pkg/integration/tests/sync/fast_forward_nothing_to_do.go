package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var FastForwardNothingToDo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Fast-forward a branch that is already up to date with its tracking branch, which says there is nothing to do",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		head := t.Git().GetCommitHash("HEAD")
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
			).
			Press(config.Keybinding{"b"})
		t.GlobalPress(config.Keybinding{"f"})

		t.ExpectToast(Equals("Nothing to fast-forward."))
		t.Views().Confirmation().IsInvisible()
		if t.Git().GetCommitHash("HEAD") != head {
			t.Fail("fast-forward with nothing to do moved the branch")
		}
	},
})

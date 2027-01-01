package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var TrackRemoteBranchReplacesTracking = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Track a remote branch from Remotes with one question, which names the tracking branch it replaces",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			EmptyCommit("one").
			CloneIntoRemote("origin").
			RunCommand([]string{"git", "push", "origin", "HEAD:refs/heads/dev"}).
			SetBranchUpstream("master", "origin/dev")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Remotes().Focus().PressEnter()
		t.Views().RemoteBranches().NavigateToLine(Contains("master")).Press(config.Keybinding{"b"})
		t.GlobalPress(config.Keybinding{"t"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Tracking branch")).
			Content(Contains("Make master track origin/master?").Contains("It tracks origin/dev now.")).
			Confirm()
		t.ExpectToast(Equals("master now tracks origin/master."))
		t.Views().Confirmation().IsInvisible()
		t.Views().RemoteBranches().PressEscape()
		t.Views().Branches().
			Focus().
			Press(config.Keybinding{"="}). // Show the tracking branch in the wider view.
			Lines(
				Contains("master").Contains("origin master").IsSelected(),
			)
	},
})

package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SetUpstream = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Set the upstream of a branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.CloneIntoRemote("origin")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The remote branch's track action asks once, then tracks it.
		t.Views().Remotes().Focus().PressEnter()
		t.Views().RemoteBranches().NavigateToLine(Contains("master")).Press(config.Keybinding{"b"})
		t.GlobalPress(config.Keybinding{"t"})
		t.ExpectPopup().Confirmation().Title(Equals("Tracking branch")).
			Content(Contains("Make master track origin/master?")).Cancel()
		t.Views().RemoteBranches().PressEscape()

		t.Views().Branches().
			Focus().
			Press(config.Keybinding{"="}). // Show the upstream in the wider view.
			Lines(
				Contains("master").DoesNotContain("origin master").IsSelected(),
			).
			Press(config.Keybinding{"b"})
		t.GlobalPress(config.Keybinding{"t"})
		t.ExpectPopup().Menu().
			Title(Equals("Tracking branch of master")).
			Select(Contains("Set the tracking branch…")).
			Confirm()

		// A short remote name is enough, and setting it asks nothing more.
		t.ExpectPopup().Prompt().
			Title(Equals("Which branch should master track?")).
			Type("origin/master").
			Confirm()
		t.ExpectToast(Equals("master now tracks origin/master."))
		t.Views().Branches().EventuallyContent(Contains("origin master")).Lines(
			Contains("master").Contains("origin master").IsSelected(),
		)
	},
})

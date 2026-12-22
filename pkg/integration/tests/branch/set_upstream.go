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
		headOID := t.Git().GetCommitHash("HEAD")
		// The remote version offers the selected ref as upstream for the checkout.
		t.Views().Remotes().Focus().PressEnter()
		t.Views().RemoteBranches().NavigateToLine(Contains("master")).Press(config.Keybinding{"b"})
		t.GlobalPress(config.Keybinding{"t"})
		t.ExpectPopup().Confirmation().Title(Equals("Set upstream branch")).
			Content(Contains("master").Contains("origin/master")).Cancel()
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
			Title(Equals("Upstream options")).
			Select(Contains(" Set upstream of selected branch")). // using leading space to disambiguate from the 'reset' option
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Contains("Full upstream tracking ref")).
			Type("refs/remotes/origin/master").
			Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Review selected branch upstream")).
			Content(Contains("master").Contains(headOID).Contains("refs/remotes/origin/master")).
			Confirm()
		t.Views().Branches().EventuallyContent(Contains("origin master")).Lines(
			Contains("master").Contains("origin master").IsSelected(),
		)
	},
})

package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkUpdateDiverged = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Choose a remote, cancel after fetching diverged history and merge the fetched tip without another fetch",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(s *Shell) {
		s.EmptyCommit("base").CloneIntoRemote("origin").CloneIntoRemote("another").SetBranchUpstream("master", "origin/master").EmptyCommit("local change")
		s.RunShellCommand(`git push ../origin "$(git commit-tree HEAD^{tree} -p HEAD~1 -m incoming)":refs/heads/master`)
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()
		before := t.Git().GetCommitHash("HEAD")
		commits.Press(config.Keybinding{"u"})
		t.Views().Menu().IsFocused().SelectedLine(Contains("origin")).Press(config.Keybinding{"<enter>"})
		t.Views().Menu().IsFocused().Content(Contains("incoming").Contains("Rebase").Contains("Merge").DoesNotContain("Fast-forward")).PressEscape()
		commits.IsFocused()
		if t.Git().GetCommitHash("HEAD") != before {
			t.Fail("HEAD moved on cancellation")
		}
		incoming := t.Git().GetCommitHash("origin/master")
		t.Shell().RunShellCommand(`git push ../origin "$(git commit-tree HEAD^{tree} -p origin/master -m later)":refs/heads/master`)
		commits.Press(config.Keybinding{"m"})
		t.Views().Menu().IsFocused().Title(Equals("Merge which tracking branch into master?")).SelectedLine(Contains("origin/master")).Press(config.Keybinding{"<enter>"})
		t.Views().Menu().IsFocused().Title(Equals("Merge")).Content(Contains("Ahead: 1").Contains("Behind: 1")).Press(config.Keybinding{"m"})
		commits.EventuallyContent(Contains("incoming"))
		if t.Git().GetCommitHash("HEAD^1") != before || t.Git().GetCommitHash("HEAD^2") != incoming {
			t.Fail("wrong merge parents")
		}
	},
})

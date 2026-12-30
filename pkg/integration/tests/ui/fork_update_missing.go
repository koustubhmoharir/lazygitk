package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkUpdateMissing = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Update offers tracking setup when a remote branch disappeared",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(s *Shell) {
		s.EmptyCommit("base").CloneIntoRemote("origin").SetBranchUpstream("master", "origin/master")
		s.RunShellCommand("git config branch.master.merge refs/heads/vanished")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		before := t.Git().GetCommitHash("HEAD")
		t.Views().Files().Focus().Press(config.Keybinding{"u"})
		t.Views().Menu().IsFocused().Content(Contains("Set tracking branch…").Contains("Pull with options…").Contains("but that branch no longer exists there")).PressEscape()
		if t.Git().GetCommitHash("HEAD") != before {
			t.Fail("missing upstream moved HEAD")
		}
	},
})

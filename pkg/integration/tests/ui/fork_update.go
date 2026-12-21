package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkUpdate = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Update fetches the tracking branch before explicitly fast-forwarding",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("base").CloneIntoRemote("origin").SetBranchUpstream("master", "origin/master")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		before := t.Git().GetCommitHash("HEAD")
		t.Shell().RunShellCommand(`git push ../origin "$(git commit-tree HEAD^{tree} -p HEAD -m incoming)":refs/heads/master`)
		t.Views().Files().Focus().Press(config.Keybinding{"u"})
		t.ExpectPopup().Menu().Title(Equals("Update")).Content(Contains("incoming").Contains("Behind: 1"))
		if got := t.Git().GetCommitHash("HEAD"); got != before {
			t.Fail("Update moved HEAD before the integration choice")
		}
		if got := t.Git().GetCommitHash("refs/remotes/origin/master"); got == before {
			t.Fail("Update did not fetch the tracking branch")
		}
		t.Views().Menu().Press(config.Keybinding{"f"})
		t.Views().Commits().EventuallyContent(Contains("incoming"))
		if got := t.Git().GetCommitHash("HEAD"); got != t.Git().GetCommitHash("refs/remotes/origin/master") {
			t.Fail("Fast-forward did not update HEAD to tracking")
		}
	},
})

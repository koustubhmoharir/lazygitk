package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowFastForward = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A submodule follows a fast-forward of the checked-out branch, on its own branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.CloneIntoRemote("origin")
		shell.SetBranchUpstream("master", "origin/master")
		shell.HardReset("HEAD~1")
		shell.RunCommand([]string{"git", "-C", "lib", "reset", "--hard", "HEAD~1"})
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		expectSubmodule(t, "v1\n", true)

		t.Views().Branches().Focus().
			NavigateToLine(Contains("master")).
			Press(config.Keybinding{"b"})
		t.Views().Menu().Press(config.Keybinding{"f"})

		t.Views().Commits().ContainsLines(Contains("update submodule"))
		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v2\n", true)
	},
})

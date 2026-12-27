package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HardResetFollowsWithRecurse = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With submodule.recurse, a clean submodule in step follows a hard reset on its branch, without a question about it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.SetConfig("submodule.recurse", "true")
		// A branch of lib at the older commit, for it to end up on.
		shell.RunCommand([]string{"git", "-C", "lib", "config", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*"})
		shell.RunCommand([]string{"git", "config", "-f", ".gitmodules", "submodule.lib.branch", "older"})
		shell.RunCommand([]string{"git", "-C", "lib", "branch", "older", "HEAD~1"})
		shell.RunCommand([]string{"git", "config", "submodule.lib.branch", "older"})
		shell.RunCommand([]string{"git", "checkout", ".gitmodules"})
		shell.RunCommand([]string{"git", "-C", "lib", "checkout", "--detach"})
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.Views().Commits().Focus().
			NavigateToLine(Contains("add submodule")).
			Press(config.Keybinding{"s"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Hard reset")).
			Content(Contains("Are you sure you want to do a hard reset?").
				DoesNotContain("Submodules with changes")).
			Confirm()

		t.Views().Files().IsEmpty()
		t.FileSystem().
			FileContent("lib/file", Equals("v1\n")).
			FileContent(".git/modules/lib/HEAD", Equals("ref: refs/heads/older\n"))
	},
})

package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HardResetKeepsOrStashes = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A hard reset to an older commit keeps a dirty submodule that was in step, or stashes its changes and checks out the older commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.SetConfig("submodule.recurse", "true")
		shell.UpdateFile("lib/file", "uncommitted\n")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		hardReset := func(item string) {
			t.Views().Commits().Focus().
				NavigateToLine(Contains("add submodule")).
				Press(config.Keybinding{"s"})
			t.Views().Menu().Press(config.Keybinding{"h"})
			t.ExpectPopup().Menu().
				Title(Equals("Hard reset")).
				Select(Contains(item)).
				Confirm()
		}

		hardReset("Keep the changes in submodules")
		t.ExpectToast(Contains("The changes in lib were kept. It is at "))
		t.Views().Commits().
			Lines(
				Contains("add submodule"),
				Contains("first commit"),
			)
		expectSubmodule(t, "uncommitted\n", true)

		// Now it is at a commit of its own as well.
		hardReset("Stash the changes in submodules")
		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v1\n", false)
		t.Shell().RunShellCommand(`test -z "$(git -C lib status --porcelain)" &&
			test "$(git -C lib show 'stash@{0}:file')" = uncommitted &&
			test "$(git -C lib log -1 --format=%s master)" = v2`)
	},
})

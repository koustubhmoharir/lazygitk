package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HardResetStashUnavailable = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A hard reset names a submodule's commits on no branch, and crosses out stashing while a submodule has a merge in progress",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.RunCommand([]string{"git", "-C", "lib", "checkout", "--detach"})
		shell.RunCommand([]string{"git", "-C", "lib", "commit", "--allow-empty", "-m", "orphan"})
		shell.CreateFileAndAdd("staged", "staged\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		hardReset := func() *MenuDriver {
			t.Views().Files().IsFocused().
				Press(keys.Files.ViewResetOptions)
			t.ExpectPopup().Menu().
				Title(Equals("")).
				Select(Contains("Hard reset")).
				Confirm()
			return t.ExpectPopup().Menu().
				Title(Equals("Hard reset"))
		}

		hardReset().
			Select(Contains("Stash the changes in submodules")).
			Tooltip(Contains("1 commit in lib is on no branch and may become unreachable.")).
			Cancel()
		t.FileSystem().PathPresent("staged")

		t.Shell().RunShellCommand(`git -C lib branch orphan &&
			git -C lib checkout -q -b other HEAD~1 &&
			echo other > lib/file && git -C lib commit -qam other &&
			git -C lib checkout -q master && echo master > lib/file && git -C lib commit -qam master &&
			! git -C lib merge other`)
		t.GlobalPress(keys.Universal.Refresh)

		hardReset().
			Select(Contains("Stash the changes in submodules")).
			Tooltip(Contains("Disabled:").Contains("while a merge is in progress")).
			Confirm().
			Tap(func() {
				t.ExpectToast(Contains("while a merge is in progress"))
			}).
			Cancel()
		t.FileSystem().PathPresent("staged")

		// The parent's reset does not disturb the merge.
		hardReset().
			Select(Contains("Keep the changes in submodules")).
			Confirm()
		t.FileSystem().PathNotPresent("staged")
		t.Shell().RunShellCommand(`git -C lib rev-parse --verify -q MERGE_HEAD &&
			test -n "$(git -C lib ls-files -u)"`)
	},
})

package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HardResetOnlySubmoduleDirty = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A hard reset in Files asks about a dirty submodule when nothing else is dirty, also with submodule.recurse, and keeps its changes and commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.SetConfig("submodule.recurse", "true")
		shell.RunCommand([]string{"git", "-C", "lib", "commit", "--allow-empty", "-m", "own"})
		shell.UpdateFile("lib/file", "uncommitted\n")
		shell.CreateFile("lib/untracked", "untracked\n")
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
				Title(Equals("Hard reset")).
				ContainsLines(
					Contains("Keep the changes in submodules").IsSelected(),
					Contains("Stash the changes in submodules"),
				).
				Tooltip(Contains("may then differ from the commit that this repository records"))
		}
		unchanged := func() {
			t.FileSystem().
				FileContent("lib/file", Equals("uncommitted\n")).
				FileContent("lib/untracked", Equals("untracked\n"))
			t.Shell().RunShellCommand(`test "$(git -C lib log -1 --format=%s)" = own &&
				test -z "$(git -C lib stash list)"`)
		}

		hardReset().Cancel()
		unchanged()

		hardReset().Confirm()
		t.Views().Files().IsFocused().
			Lines(
				Contains("lib"),
			)
		unchanged()
	},
})

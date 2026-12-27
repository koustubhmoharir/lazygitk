package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardNestedStagedCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x on a submodule unstages a commit of a submodule below it, and warns about leaving it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupNestedSubmodules(shell)
		shell.RunCommand([]string{"git", "-C", "modules/outerSubPath/modules/innerSubPath", "checkout", "--detach"})
		shell.RunCommand([]string{"git", "-C", "modules/outerSubPath/modules/innerSubPath", "commit", "--allow-empty", "-m", "orphan"})
		shell.RunCommand([]string{"git", "-C", "modules/outerSubPath", "add", "modules/innerSubPath"})
		shell.UpdateFile("modules/outerSubPath/outer", "uncommitted\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused().
			NavigateToLine(Contains("outerSubPath")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("modules/outerSubPath")).
					Content(Contains("The staged change of submodule modules/outerSubPath/modules/innerSubPath").
						Contains("1 commit of submodule modules/outerSubPath/modules/innerSubPath is on no branch.")).
					Select(Contains("Stash uncommitted changes")).
					Confirm()
			}).
			IsEmpty()

		t.Shell().RunShellCommand(`test -z "$(git -C modules/outerSubPath status --porcelain --ignore-submodules=none)" &&
			test "$(git -C modules/outerSubPath/modules/innerSubPath rev-parse HEAD)" = "$(git -C modules/outerSubPath rev-parse HEAD:modules/innerSubPath)"`)
	},
})

package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var NukeWarnsAboutCommitsOnNoBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Nuking the working tree warns before leaving commits of a submodule on no branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("sub", "sub")
		shell.Commit("add submodule")
		shell.RunCommand([]string{"git", "-C", "sub", "checkout", "--detach"})
		shell.RunCommand([]string{"git", "-C", "sub", "commit", "--allow-empty", "-m", "orphan"})
		shell.CreateFile("untracked", "untracked\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused().
			Press(keys.Files.ViewResetOptions).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("")).
					Select(Contains("Nuke working tree")).
					Confirm()

				t.ExpectPopup().Confirmation().
					Title(Equals("Nuke working tree")).
					Content(Contains("1 commit of submodule sub is on no branch.").
						Contains("will be hard to find again").
						DoesNotContain("stashed")).
					Cancel()
			})

		t.FileSystem().PathPresent("untracked")
		t.Shell().RunShellCommand(`test "$(git -C sub log -1 --format=%s)" = orphan`)
	},
})

package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var NukeRefused = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Nuking the working tree changes nothing with an operation in progress in a submodule, or where it would overwrite a new submodule",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("replaced", "file\n")
		shell.Commit("first commit")
		shell.CloneIntoSubmodule("sub", "sub")
		shell.Commit("add submodule")

		shell.RunCommand([]string{"git", "-C", "sub", "checkout", "-b", "side"})
		shell.RunCommand([]string{"git", "-C", "sub", "commit", "--allow-empty", "-m", "side"})
		shell.RunCommand([]string{"git", "-C", "sub", "checkout", "master"})
		shell.RunCommand([]string{"git", "-C", "sub", "merge", "--no-ff", "--no-commit", "side"})
		shell.UpdateFile("sub/replaced", "uncommitted\n")
		shell.CreateFile("untracked", "untracked\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		nuke := func(message string) {
			t.Views().Files().IsFocused().
				Press(keys.Files.ViewResetOptions).
				Tap(func() {
					t.ExpectPopup().Menu().
						Title(Equals("")).
						Select(Contains("Nuke working tree")).
						Confirm()

					t.ExpectPopup().Alert().
						Title(Equals("Error")).
						Content(Contains(message)).
						Confirm()
				})
		}

		nuke("while a merge is in progress")
		t.FileSystem().
			PathPresent("untracked").
			FileContent("sub/replaced", Equals("uncommitted\n"))
		t.Shell().RunShellCommand(`git -C sub rev-parse --verify MERGE_HEAD &&
			test -z "$(git -C sub stash list)"`)

		t.Shell().RunShellCommand(`git -C sub merge --abort &&
			git rm -q replaced &&
			git -c protocol.file.allow=always submodule add -q ../sub replaced &&
			echo new > replaced/new`)
		t.GlobalPress(keys.Universal.Refresh)

		nuke("has a file at replaced, so the submodule replaced would be overwritten")
		t.FileSystem().
			PathPresent("untracked").
			FileContent("replaced/new", Equals("new\n")).
			FileContent("sub/replaced", Equals("uncommitted\n"))
	},
})

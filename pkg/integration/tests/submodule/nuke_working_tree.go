package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var NukeWorkingTree = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Nuking the working tree stashes a submodule's changes, returns it to HEAD's commit and keeps a new submodule, also with submodule.recurse",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "parent\n")
		shell.Commit("first commit")
		shell.CloneIntoSubmodule("sub", "sub")
		shell.Commit("add submodule")
		shell.SetConfig("submodule.recurse", "true")

		// A newer commit, staged in the parent, with changes on top of it.
		shell.RunCommand([]string{"git", "-C", "sub", "checkout", "-b", "work"})
		shell.UpdateFile("sub/file", "committed\n")
		shell.RunCommand([]string{"git", "-C", "sub", "commit", "-am", "newer"})
		shell.RunCommand([]string{"git", "add", "sub"})
		shell.UpdateFile("sub/file", "uncommitted\n")
		shell.CreateFile("sub/untracked", "untracked\n")

		shell.CloneIntoSubmodule("added", "added")
		shell.UpdateFile("added/file", "added change\n")
		shell.CreateFile("added/untracked", "added untracked\n")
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
					Content(Contains("will be stashed, with untracked files:\nsub").
						Contains("New submodules will stay in their directories, untracked: added").
						DoesNotContain("on no branch")).
					Confirm()
			}).
			Lines(
				Contains("?? added"),
			)

		t.FileSystem().
			FileContent("sub/file", Equals("parent\n")).
			PathNotPresent("sub/untracked").
			FileContent(".git/modules/sub/HEAD", Equals("ref: refs/heads/master\n")).
			FileContent("added/file", Equals("added change\n")).
			FileContent("added/untracked", Equals("added untracked\n"))

		t.Shell().RunShellCommand(`test -z "$(git -C sub status --porcelain)" &&
			test "$(git -C sub rev-parse HEAD)" = "$(git rev-parse HEAD:sub)" &&
			test "$(git -C sub show 'stash@{0}:file')" = uncommitted &&
			test "$(git -C sub show 'stash@{0}^3:untracked')" = untracked &&
			test "$(git -C sub log -1 --format=%s work)" = newer`)
	},
})

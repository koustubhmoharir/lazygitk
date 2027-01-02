package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Remove = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Remove a submodule",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("my_submodule_name", "my_submodule_path")
		shell.GitAddAll()
		shell.Commit("add submodule")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		gitDirSubmodulePath := ".git/modules/my_submodule_name"
		t.FileSystem().PathPresent(gitDirSubmodulePath)

		t.Views().Submodules().Focus().
			Lines(
				Contains("my_submodule_name").IsSelected(),
			).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Remove the submodule my_submodule_name?")).
					Content(Equals("Its directory and its local repository will be deleted, with any uncommitted changes and unpushed commits.")).
					Confirm()
			}).
			IsEmpty()

		t.Views().Files().Focus().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  M  .gitmodules"),
				Equals("  D  my_submodule_path"),
			).
			SelectNextItem()

		// .gitmodules is a text file, shown as its staged change; the submodule itself is shown by Git's diff.
		t.Views().Main().ContainsLines(
			Contains("- [submodule \"my_submodule_name\"]"),
			Contains("-   path = my_submodule_path"),
			Contains("-   url = ../my_submodule_name"),
		)

		t.FileSystem().PathNotPresent(gitDirSubmodulePath)
	},
})

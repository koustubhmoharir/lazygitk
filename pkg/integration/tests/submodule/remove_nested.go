package submodule

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RemoveNested = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Remove a nested submodule",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupNestedSubmodules(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		gitDirSubmodulePath, _ := filepath.Abs(".git/modules/outerSubName/modules/innerSubName")
		t.FileSystem().PathPresent(gitDirSubmodulePath)

		t.Views().Submodules().Focus().
			Lines(
				Equals("outerSubName").IsSelected(),
				Equals("  - innerSubName"),
			).
			SelectNextItem().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Remove the submodule outerSubName/innerSubName?")).
					Content(Equals("Its directory and its local repository will be deleted, with any uncommitted changes and unpushed commits.")).
					Confirm()
			}).
			Lines(
				Equals("outerSubName").IsSelected(),
			).
			Press(keys.Universal.GoInto)

		t.ExpectToast(Equals("Opened outerSubPath"))

		t.Views().Files().IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  M  .gitmodules"),
				Equals("  ▼ modules"),
				Equals("    D  innerSubPath"),
			).
			NavigateToLine(Contains(".gitmodules"))

		// .gitmodules is a text file, shown as its staged change; the submodule itself is shown by Git's diff.
		t.Views().Main().ContainsLines(
			Contains("- [submodule \"innerSubName\"]"),
			Contains("-   path = modules/innerSubPath"),
			Contains("-   url = ../innerSubmodule"),
		)

		t.FileSystem().PathNotPresent(gitDirSubmodulePath)
	},
})

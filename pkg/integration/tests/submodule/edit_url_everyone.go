package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var EditUrlEveryone = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Change the URL of a submodule for everyone: .gitmodules changes, and so does this clone",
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
		t.Views().Submodules().
			Focus().
			Lines(
				Contains("my_submodule_name").IsSelected(),
			).
			Press(keys.Universal.Edit)

		t.ExpectPopup().Menu().
			Title(Equals("Edit my_submodule_name")).
			Select(Contains("Change the URL")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Equals("URL of my_submodule_name:")).
			InitialText(Contains("my_submodule_name")).
			Clear().
			Type("https://example.com/other.git").
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Change the URL of my_submodule_name for whom?")).
			Select(Contains("Everyone, in .gitmodules")).
			Confirm()

		t.FileSystem().FileContent(".gitmodules", Contains("url = https://example.com/other.git"))
		t.FileSystem().FileContent(".git/config", Contains("url = https://example.com/other.git"))

		t.Views().Submodules().
			Tap(func() {
				t.Views().Main().
					ContainsLines(
						Contains("Url:  https://example.com/other.git"),
					).
					Content(DoesNotContain("This clone uses"))
			})
	},
})

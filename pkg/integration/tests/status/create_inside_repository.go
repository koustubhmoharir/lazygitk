package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CreateInsideRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n r asks before it opens the top directory of the open repository, and before it creates a repository inside it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	// The test folders are inside lazygitk's own checkout. The ceiling is the folder above them, so that
	// Git does not find that checkout from the folders the new repositories are created in.
	ExtraEnvVars: map[string]string{"GIT_CEILING_DIRECTORIES": "{{actualPath}}/.."},
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "file")
		shell.Commit("initial commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().Focus().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"r"})
		t.ExpectPopup().Prompt().Title(Equals("Create a repository in:")).Clear().Type("../repo").Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Open repository")).
			Content(Contains("is already a repository. Open it?")).
			Cancel()

		t.Views().Status().Focus().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"r"})
		t.ExpectPopup().Prompt().Title(Equals("Create a repository in:")).Clear().Type("sub").Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Create repository")).
			Content(Contains("is inside the repository").Contains("Create a separate repository there?")).
			Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Initial branch:")).Clear().Confirm()

		t.ExpectToast(Contains("Created a repository in"))
		t.ExpectToast(Equals("Opened sub"))
		t.Views().Status().Content(Contains("sub → master"))
	},
})

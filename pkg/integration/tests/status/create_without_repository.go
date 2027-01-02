package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CreateWithoutRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n r from the empty workspace creates a repository in a new directory, with Git's default branch, and opens it",
	ExtraCmdArgs: []string{},
	// The test folders are inside lazygitk's own checkout. The ceiling is the folder above them, so that
	// Git does not find that checkout from the folders the new repositories are created in.
	ExtraEnvVars: map[string]string{"GIT_CEILING_DIRECTORIES": "{{actualPath}}/.."},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().NotARepository = "skip"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("../plain")
		shell.Chdir("../plain")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().Content(Contains("No repository open"))
		t.Views().Status().Focus().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"r"})
		t.ExpectPopup().Prompt().Title(Equals("Create a repository in:")).Clear().Type("../fresh").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Initial branch:")).Clear().Confirm()

		t.ExpectToast(Contains("Created a repository in"))
		t.Views().Status().Content(Contains("fresh"))
		t.FileSystem().PathPresent("../fresh/.git")
	},
})

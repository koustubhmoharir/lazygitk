package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CreateRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n r in Status creates a repository in a missing directory with the chosen initial branch, refuses an invalid branch name, and opens the new repository",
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
		t.ExpectPopup().Prompt().Title(Equals("Create a repository in:")).Clear().Type("../fresh/nested").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Initial branch:")).Clear().Type("bad..name").Confirm()
		t.ExpectToast(Equals("bad..name isn't a valid branch name."))
		t.ExpectPopup().Prompt().Title(Equals("Initial branch:")).InitialText(Equals("bad..name")).Clear().Type("trunk").Confirm()

		t.ExpectToast(Contains("Created a repository in"))
		t.ExpectToast(Equals("Opened nested"))
		t.Views().Status().Content(Contains("nested"))
		t.Views().Status().Content(Contains("nested → trunk"))
	},
})

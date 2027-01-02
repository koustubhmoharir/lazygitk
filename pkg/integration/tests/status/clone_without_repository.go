package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CloneWithoutRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n c from the empty workspace clones a repository into a directory beside the launch directory, and opens the clone",
	ExtraCmdArgs: []string{},
	// The test folders are inside lazygitk's own checkout. The ceiling is the folder above them, so that
	// Git does not find that checkout from the folders the new repositories are created in.
	ExtraEnvVars: map[string]string{"GIT_CEILING_DIRECTORIES": "{{actualPath}}/.."},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().NotARepository = "skip"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("../source")
		shell.Chdir("../source")
		shell.Init()
		shell.CreateFileAndAdd("source.txt", "source")
		shell.Commit("source commit")
		shell.CreateDir("../plain")
		shell.Chdir("../plain")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().Focus().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("URL to clone:")).Type("../source").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Clone into:")).Clear().Type("../cloned").Confirm()

		t.ExpectToast(Contains("Cloned into"))
		t.Views().Status().Content(Contains("cloned"))
		t.FileSystem().PathPresent("../cloned/source.txt")
	},
})

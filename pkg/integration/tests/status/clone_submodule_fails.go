package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CloneSubmoduleFails = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n c opens the clone when its submodule cannot be cloned, and names the submodule that is not checked out",
	ExtraCmdArgs: []string{},
	ExtraEnvVars: map[string]string{"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "protocol.file.allow", "GIT_CONFIG_VALUE_0": "always"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "file")
		shell.Commit("initial commit")
		shell.CreateDir("../submodule")
		shell.Chdir("../submodule")
		shell.Init()
		shell.CreateFileAndAdd("inner", "inner")
		shell.Commit("inner commit")
		shell.Chdir("..")
		shell.CreateDir("source")
		shell.Chdir("source")
		shell.Init()
		shell.CreateFileAndAdd("source.txt", "source")
		shell.Commit("source commit")
		shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "add", "../submodule", "modules/sub"})
		shell.Commit("add submodule")
		// The submodule's repository is gone, so its clone fails.
		shell.RunCommand([]string{"rm", "-rf", "../submodule"})
		shell.Chdir("../repo")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().Focus().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("URL to clone:")).Type("../source").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Clone into:")).Clear().Type("../cloned").Confirm()

		t.ExpectToast(Equals("Opened cloned"))
		t.ExpectPopup().Alert().
			Title(Equals("Clone repository")).
			Content(Contains("Cloned into").Contains("these submodules were not checked out:").Contains("modules/sub")).
			Confirm()
		t.Views().Status().Content(Contains("cloned"))
		t.FileSystem().PathPresent("../cloned/source.txt")
	},
})

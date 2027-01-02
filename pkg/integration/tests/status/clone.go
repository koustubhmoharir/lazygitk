package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Clone = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n c in Status clones a repository with a submodule into a new directory, checks out the submodule, and opens the clone",
	ExtraCmdArgs: []string{},
	// Git refuses file-protocol submodules by default; the clone's own submodule update needs them allowed.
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
		shell.Chdir("../repo")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().Focus().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("URL to clone:")).Type("../source").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Clone into:")).Clear().Type("../cloned").Confirm()

		t.ExpectToast(Contains("Cloned into"))
		t.ExpectToast(Equals("Opened cloned"))
		t.Views().Status().Content(Contains("cloned"))
		t.FileSystem().PathPresent("../cloned/source.txt")
		t.FileSystem().PathPresent("../cloned/modules/sub/inner")
	},
})

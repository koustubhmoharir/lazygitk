package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

func setupNestedSubmodules(shell *Shell) {
	// we're going to have a directory structure like this:
	// project
	//  - repo/modules/outerSubName/modules/innerSubName/
	//
	shell.CreateFileAndAdd("rootFile", "rootStuff")
	shell.Commit("initial repo commit")

	shell.Chdir("..")
	shell.CreateDir("innerSubmodule")
	shell.Chdir("innerSubmodule")
	shell.Init()
	shell.CreateFileAndAdd("inner", "inner")
	shell.Commit("initial inner commit")

	shell.Chdir("..")
	shell.CreateDir("outerSubmodule")
	shell.Chdir("outerSubmodule")
	shell.Init()
	shell.CreateFileAndAdd("outer", "outer")
	shell.Commit("initial outer commit")
	shell.CreateDir("modules")
	// the git config (-c) parameter below is required
	// to let git create a file-protocol/path submodule
	shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "add", "--name", "innerSubName", "../innerSubmodule", "modules/innerSubPath"})
	shell.Commit("add dependency as innerSubmodule")

	shell.Chdir("../repo")
	shell.CreateDir("modules")
	shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "add", "--name", "outerSubName", "../outerSubmodule", "modules/outerSubPath"})
	shell.Commit("add dependency as outerSubmodule")
	shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "update", "--init", "--recursive"})
}

// useDefaultKeys loads the shipped keys, for the paths that the tests' config
// does not have, such as g u s in Files.
func useDefaultKeys(appConfig *config.AppConfig) {
	loaded := appConfig.GetUserConfig()
	appearance := loaded.Gui
	*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
	loaded.Gui = appearance
	loaded.DisableStartupPopups = true
	loaded.Git.AutoFetch = false
	loaded.Git.AutoRefresh = false
	loaded.Git.AutoDetectExternalChanges = false
	loaded.Git.Log.ShowGraph = "never"
}

// updateFromPrefixMenu finishes g u s after its g.
func updateFromPrefixMenu(t *TestDriver) {
	t.Views().Menu().Press(config.Keybinding{"u"}).Press(config.Keybinding{"s"})
}

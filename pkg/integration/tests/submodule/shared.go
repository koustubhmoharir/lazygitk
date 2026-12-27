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

// setupFollowedSubmodule leaves the parent on master, which records v2 of the
// submodule lib, with the branch old recording v1. lib's remote is a local bare
// repository, and lib is on its master.
func setupFollowedSubmodule(shell *Shell) {
	shell.EmptyCommit("first commit")
	shell.RunCommand([]string{"git", "init", "--bare", "-b", "master", "../lib.git"})
	shell.RunCommand([]string{"git", "clone", "../lib.git", "../libwork"})
	shell.Chdir("../libwork")
	shell.CreateFileAndAdd("file", "v1\n")
	shell.Commit("v1")
	shell.RunCommand([]string{"git", "push", "origin", "HEAD:master"})
	shell.Chdir("../repo")
	// The -c parameter lets git add a submodule by path.
	shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "add", "../lib.git", "lib"})
	shell.Commit("add submodule")
	shell.RunCommand([]string{"git", "branch", "old"})
	shell.UpdateFile("lib/file", "v2\n")
	shell.RunCommand([]string{"git", "-C", "lib", "commit", "-am", "v2"})
	shell.RunCommand([]string{"git", "-C", "lib", "push", "origin", "master"})
	shell.GitAddAll()
	shell.Commit("update submodule")
}

// setupTopicUpdatingSubmodule leaves the parent on master with lib at v1. topic
// records v2 of lib, and each branch adds one file.
func setupTopicUpdatingSubmodule(shell *Shell, masterFile, topicFile string) {
	setupFollowedSubmodule(shell)
	shell.RunCommand([]string{"git", "branch", "topic"})
	shell.HardReset("old")
	shell.RunCommand([]string{"git", "-C", "lib", "reset", "--hard", "HEAD~1"})
	shell.CreateFileAndAdd(masterFile, "master\n")
	shell.Commit("master change")
	shell.RunCommand([]string{"git", "checkout", "topic"})
	shell.RunCommand([]string{"git", "-C", "lib", "reset", "--hard", "origin/master"})
	shell.CreateFileAndAdd(topicFile, "topic\n")
	shell.Commit("topic change")
	shell.RunCommand([]string{"git", "checkout", "master"})
	shell.RunCommand([]string{"git", "-C", "lib", "reset", "--hard", "HEAD~1"})
}

// expectSubmodule checks lib's file and whether lib is on its master or detached.
func expectSubmodule(t *TestDriver, content string, onBranch bool) {
	head := DoesNotContain("ref:")
	if onBranch {
		head = Equals("ref: refs/heads/master\n")
	}
	t.FileSystem().
		FileContent("lib/file", Equals(content)).
		FileContent(".git/modules/lib/HEAD", head)
}

// switchToBranch is s c on a branch.
func switchToBranch(t *TestDriver, name string) {
	t.Views().Branches().Focus().
		NavigateToLine(Contains(name)).
		Press(config.Keybinding{"s"})
	t.Views().Menu().Press(config.Keybinding{"c"})
}

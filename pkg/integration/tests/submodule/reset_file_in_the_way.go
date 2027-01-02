package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ResetFileInTheWay = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A hard reset is refused when the target has a file where a submodule is checked out",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.RunCommand([]string{"git", "checkout", "-q", "-b", "file-lib", "old"})
		shell.RunCommand([]string{"git", "rm", "-rqf", "lib"})
		shell.CreateFileAndAdd("lib", "file\n")
		shell.Commit("file for lib")
		shell.RunCommand([]string{"git", "checkout", "-q", "master"})
		shell.RunCommand([]string{"git", "-c", "protocol.file.allow=always", "submodule", "update", "--init", "lib"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("file-lib")).
			Press(config.Keybinding{"s"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("Can't reset: ").
				Contains("file for lib has a file at lib, so the submodule lib would be overwritten")).
			Confirm()

		t.Git().CurrentBranchName("master")
		t.FileSystem().FileContent("lib/file", Equals("v2\n"))
	},
})

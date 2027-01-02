package status

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CloneFolderTaken = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n c refuses a directory that is not empty, and reopens the prompt with the directory that was typed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "file")
		shell.Commit("initial commit")
		shell.CreateDir("../source")
		shell.Chdir("../source")
		shell.Init()
		shell.CreateFileAndAdd("source.txt", "source")
		shell.Commit("source commit")
		shell.CreateDir("../taken")
		shell.CreateFile("../taken/existing.txt", "existing")
		shell.Chdir("../repo")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Status().Focus().Press(config.Keybinding{"n"})
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("URL to clone:")).Type("../source").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Clone into:")).Clear().Type("../taken").Confirm()

		t.ExpectToast(Contains("already exists and isn't empty."))
		t.ExpectPopup().Prompt().Title(Equals("Clone into:")).InitialText(Equals("../taken")).Cancel()
		t.Views().Status().IsFocused()
		t.FileSystem().PathNotPresent("../taken/source.txt")
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditExistence = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Taking every line from a tracked working file leaves an empty file on disk, not a removed one: Ctrl+S writes the empty file, and the subtitle does not warn about a deletion",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("gone.txt", "one\n")
		shell.Commit("first")

		shell.UpdateFile("gone.txt", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "gone.txt")

		// The working file's only line is taken away. Both sides had the file, so it stays.
		t.Views().Main().NavigateToLine(Contains("two"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Subtitle(DoesNotContain("saving deletes the file from disk"))
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("gone.txt", Equals(""))
		t.FileSystem().PathPresent("gone.txt")
	},
})

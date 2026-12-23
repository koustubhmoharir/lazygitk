package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditAddedIndex = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In Committed ↔ Staged, a newly added file's staged version is emptied by x: the view warns that saving takes the file out of the index, and Ctrl+S removes the entry while the file stays on disk",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("keep.txt", "keep\n")
		shell.Commit("first")

		shell.CreateFileAndAdd("new.txt", "fresh\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "new.txt")

		// Ctrl+PageDown moves from Committed ↔ Working to Committed ↔ Staged, where the file has no committed side.
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().NavigateToLine(Contains("+ fresh"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Subtitle(Contains("saving takes the file out of the index"))

		// Saving removes the entry from the index, and the file stays on disk.
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		dumpToFile(t, "git ls-files --cached new.txt", "index-new.txt")
		t.FileSystem().FileContent("index-new.txt", Equals(""))
		t.FileSystem().FileContent("new.txt", Equals("fresh\n"))
	},
})

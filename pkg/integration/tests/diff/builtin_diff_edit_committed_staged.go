package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditCommittedStaged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In Committed ↔ Staged, x edits the staged version: taking the committed line out of the index and saving leaves the file on disk untouched; a newly added file is taken out of the index by saving, with the warning, and stays on disk",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("added.txt", "one\ntwo\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
		shell.CreateFileAndAdd("new.txt", "fresh\n")
		shell.DeleteFileAndAdd("added.txt")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		savedWorking := notesWith("staged five", "unstaged fifteen")
		openBuiltinWorkingFile(t, "notes.txt")

		// Tab moves from Committed ↔ Working to Committed ↔ Staged.
		t.Views().Main().Press(config.Keybinding{"<tab>"})
		t.Views().Main().NavigateToLine(Contains("- line 5"))
		pressEditPath(t, t.Views().Main(), "t", "h", "r")
		t.Views().Main().Press(config.Keybinding{"<down>"})
		t.Views().Main().SelectedLines(Contains("- line 5"), Contains("+ staged five"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Committed and Staged"))

		// The index is the side saved; the file is untouched.
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("staged five", "line 15")))
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("line 5", "line 15")))
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
	},
})

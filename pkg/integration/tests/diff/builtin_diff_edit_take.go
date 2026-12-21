package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditTake = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In the built-in view of a working file, x takes the other side's selected line as an unsaved edit: the rows change, nothing reaches the file or the index until Ctrl+S, z u and z r undo and redo the rows, and undoing a saved edit makes the file unsaved again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		savedWorking := notesWith("staged five", "unstaged fifteen")
		stagedOnly := notesWith("staged five", "line 15")
		takenWorking := notesWith("staged five", "line 15\nunstaged fifteen")

		openBuiltinWorkingFile(t, "notes.txt")

		// The committed line 15 is deleted in the working file. x takes it back, so the deletion row
		// goes, and the added row stays.
		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(DoesNotContain("- line 15"))
		t.Views().Main().Content(Contains("+ unstaged fifteen"))

		// Nothing reached the file or the index yet.
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(stagedOnly))

		// z u takes the edit back, and the deletion row is there again. z r brings the edit back.
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.Views().Main().Content(Contains("- line 15"))
		pressEditPath(t, t.Views().Main(), "z", "r")
		t.Views().Main().Content(DoesNotContain("- line 15"))

		// Ctrl+S writes the working side, and the index stays as it was.
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(takenWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(stagedOnly))

		// The saved edit can be undone, which makes the side unsaved again: saving then writes the old
		// content back.
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.Views().Main().Content(Contains("- line 15"))
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
	},
})

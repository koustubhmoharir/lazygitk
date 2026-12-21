package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditNothingToUndo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With nothing to undo in the built-in view of a working file, z u does nothing: it is not the reflog undo, so HEAD, the branch and the reflog stay as they were",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("staged five", "line 15"))
		shell.Commit("second")
		shell.UpdateFile("notes.txt", notesWith("staged five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		dumpToFile(t, "git rev-parse HEAD", "head-before")
		dumpToFile(t, "git reflog --format=%H", "reflog-before")

		openBuiltinWorkingFile(t, "notes.txt")
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.ExpectToast(Contains("Nothing to undo in the Working side"))

		// Nothing moved: the same commit is checked out, and the reflog has the same entries.
		t.Shell().RunShellCommand(`[ "$(git rev-parse HEAD)" = "$(cat head-before)" ] && [ "$(git reflog --format=%H)" = "$(cat reflog-before)" ] && echo same > unchanged-check`)
		t.FileSystem().FileContent("unchanged-check", Equals("same\n"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("staged five", "unstaged fifteen")))
	},
})

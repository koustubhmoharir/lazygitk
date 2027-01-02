package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AllFilesDelete = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Delete an ignored file, then the ignored files of a directory, from All files with x; a tracked file in the directory stays",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(".gitignore", "build/\n*.log\n").
			CreateFileAndAdd("tracked.txt", "one").
			Commit("first").
			UpdateFile("tracked.txt", "changed")
		shell.CreateFile("debug.log", "log")
		shell.CreateFile("build/out.o", "object")
		shell.CreateFile("build/keep.txt", "kept")
		shell.RunCommand([]string{"git", "add", "-f", "build/keep.txt"}).
			Commit("keep")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("tracked.txt"))
		t.GlobalPress(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})

		// x on a tracked file is disabled, and says where discarding is.
		t.Views().AllFiles().
			IsFocused().
			NavigateToLine(Contains("tracked.txt")).
			Press(config.Keybinding{"x"})
		t.ExpectToast(Equals("Disabled: Only ignored files can be deleted here. Use Files to discard changes."))

		// An ignored file is deleted after a question that gives its size.
		t.Views().AllFiles().
			NavigateToLine(Contains("debug.log")).
			Press(config.Keybinding{"x"}).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Delete ignored files")).
					Content(Equals("Delete debug.log from disk (3 B)? It is ignored, so Git has no copy.")).
					Confirm()
			})
		t.ExpectToast(Equals("Deleted 1 file"))
		t.FileSystem().PathNotPresent("debug.log")

		// The ignored files of a folder are deleted, whether the folder is open or not; the tracked file in it stays, and so does the folder.
		t.Views().AllFiles().
			NavigateToLine(Contains("▶ build")).
			Press(config.Keybinding{"x"}).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Delete ignored files")).
					Content(Equals("Delete the 1 ignored file in build from disk (6 B)? Git has no copy of it. 1 tracked file in it stays.")).
					Confirm()
			})
		t.ExpectToast(Equals("Deleted 1 file"))
		t.FileSystem().PathNotPresent("build/out.o")
		t.FileSystem().FileContent("build/keep.txt", Equals("kept"))
	},
})

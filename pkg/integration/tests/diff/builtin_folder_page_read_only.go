package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPageReadOnly = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A folder's page is read-only: x, staging and saving do nothing there and say to open the file with Enter; Space switches Row and Text",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupFolderPageConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("src/a.txt", notesWith("changed five", "line 15"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("src"))
		pressEditPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		t.Views().Files().PressEnter()

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("changed five"))

		// None of these changes anything, and none of them opens a prompt.
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		// Staging and editing a hunk are crossed out, and the reason says how to change the file. A
		// crossed-out item keeps its menu open, and each Escape steps back one menu.
		for _, path := range [][]string{{"e", "h"}, {"g", "h", "s"}} {
			pressEditPath(t, t.Views().Main(), path...)
			t.ExpectToast(Contains("Open the file with Enter to change it"))
			for i := 0; i < len(path)-1; i++ {
				t.Views().Menu().PressEscape()
			}
			t.Views().Main().IsFocused()
		}
		t.Views().Confirmation().IsInvisible()
		t.FileSystem().FileContent("src/a.txt", Equals(notesWith("changed five", "line 15")))
		t.Views().Main().Content(Contains("changed five"))

		// Space switches to Text, where the caret moves over the page, and back to Row.
		t.Views().Main().Press(config.Keybinding{"<space>"})
		t.Views().Main().IsFocused()
		t.Views().Main().Press(config.Keybinding{"<space>"})
		t.Views().Main().Content(Contains("changed five"))
		t.FileSystem().FileContent("src/a.txt", Equals(notesWith("changed five", "line 15")))

		// y d copies the selected row's diff, which is the comparison's.
		t.Views().Main().NavigateToLine(Contains("changed five"))
		pressEditPath(t, t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals("changed five\n"))

		// e e opens the file of the selected row at its line. The external editor writes a file in the
		// worktree, which the page then lists, so this comes last.
		pressEditPath(t, t.Views().Main(), "e", "e")
		t.FileSystem().FileContent("edit-command", Contains("src/a.txt:"))
	},
})

// setupFolderPageConfig is setupBuiltinEditConfig, with the clipboard and the editor written to files, as they are checked there.
func setupFolderPageConfig(cfg *config.AppConfig) {
	setupBuiltinEditConfig(cfg)
	cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	cfg.GetUserConfig().OS.EditAtLine = "echo {{filename}}:{{line}} > edit-command"
}

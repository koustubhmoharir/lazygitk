package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditUntracked = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "An untracked file in the built-in view: x on all its rows empties it, with the warning that saving deletes the file; u u brings the rows back, and Ctrl+S deletes the file from disk",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("keep.txt", "keep\n")
		shell.Commit("first")
		shell.CreateFile("new.txt", "one\ntwo\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "new.txt")

		// Both rows are selected by a range, and x takes them out: the file then has no lines, and
		// the view warns that saving deletes it.
		t.Views().Main().NavigateToLine(Contains("+ two"))
		pressEditPath(t, t.Views().Main(), "t", "h", "r")
		t.Views().Main().Press(config.Keybinding{"<up>"})
		t.Views().Main().SelectedLines(Contains("+ one"), Contains("+ two"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Committed and Working"))
		t.Views().Main().Subtitle(Contains("saving deletes the file from disk"))
		t.FileSystem().FileContent("new.txt", Equals("one\ntwo\n"))

		// u u brings the rows back, and the warning goes with the edit.
		pressEditPath(t, t.Views().Main(), "u", "u")
		t.Views().Main().Content(Contains("+ one")).Content(Contains("+ two"))
		t.Views().Main().Subtitle(DoesNotContain("saving deletes the file from disk"))

		// x again, and Ctrl+S deletes the file, since the side has no lines to write.
		t.Views().Main().NavigateToLine(Contains("+ two"))
		pressEditPath(t, t.Views().Main(), "t", "h", "r")
		t.Views().Main().Press(config.Keybinding{"<up>"})
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Committed and Working"))
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().PathNotPresent("new.txt")
	},
})

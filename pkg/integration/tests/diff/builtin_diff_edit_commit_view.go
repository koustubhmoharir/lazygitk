package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditCommitView = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "While a commit's diff is in the built-in view, a working file selected in Files is not edited by x, u u or Ctrl+S: they act on the commit's diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("notes.txt", notesWith("committed five", "line 15"))
		shell.Commit("second")
		shell.UpdateFile("notes.txt", notesWith("committed five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		savedWorking := notesWith("committed five", "unstaged fifteen")

		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			Tap(func() {
				t.Views().Main().Content(Contains("+committed five"))
			})
		t.Views().Commits().Press(config.Keybinding{"0"})
		t.Views().Main().IsFocused()

		// The Files selection still names the working file, but the view shows the commit's diff.
		t.Views().Main().NavigateToLine(Contains("-line 5"))
		t.Views().Main().Press(config.Keybinding{"x"})
		// x on a commit's diff asks about discarding those lines from the commit; that question is
		// declined, so the rest of the check runs in the same state.
		t.ExpectPopup().Confirmation().Title(Contains("")).Content(Contains("discard the selected lines from this commit")).Cancel()
		t.Views().Main().IsFocused()

		// u u in a commit's diff is the reflog undo, which asks first; that question is declined.
		pressEditPath(t, t.Views().Main(), "u", "u")
		t.ExpectPopup().Confirmation().
			Title(Contains("Undo")).
			Content(Contains("soft reset")).
			Cancel()
		t.Views().Main().IsFocused()

		// Ctrl+S in the commit's diff saves nothing and opens nothing: the view stays as it is.
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.Views().Main().IsFocused()

		// The working file, the index and the commit are as they were.
		t.FileSystem().FileContent("notes.txt", Equals(savedWorking))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("committed five", "line 15")))
		t.Views().Main().Content(Contains("+committed five"))
	},
})

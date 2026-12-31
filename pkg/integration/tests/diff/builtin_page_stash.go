package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinPageStash = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A stash entry, with the built-in view, shows a page of its files, untracked ones included: Enter opens a tracked file among the stash's files and Escape returns; Enter on an untracked file says why it is not opened, and the page is read-only",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("changed five", "line 15"))
		shell.CreateFile("untracked.txt", "new one\n")
		shell.RunCommand([]string{"git", "stash", "push", "--include-untracked", "-m", "wip"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Stash().
			Focus().
			Press(keys.Universal.FocusMainView)

		main := t.Views().Main().
			IsFocused().
			Title(Equals("Stash")).
			Content(Contains("wip")).
			Content(Contains("notes.txt")).
			Content(Contains("untracked.txt")).
			Content(Contains("changed five"))

		// Enter on a tracked file's line opens the stash's files with that file selected.
		main.NavigateToLine(Contains("changed five")).PressEnter()
		t.Views().CommitFiles().
			SelectedLine(Contains("notes.txt"))
		main.IsFocused().
			SelectedLines(Contains("changed five")).
			PressEscape()

		// Escape goes back to the page where it was left.
		main.IsFocused().
			Title(Equals("Stash")).
			SelectedLines(Contains("changed five"))

		// The untracked files are not among the stash's files, and Enter says so.
		main.NavigateToLine(Contains("new one")).PressEnter()
		t.ExpectToast(Equals("The untracked files of a stash are not listed on their own."))
		main.IsFocused()

		// Its lines are copied as those of the other files.
		pressEditPath(t, t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.FileSystem().FileContent("clipboard", Equals("new one\n"))

		// Staging and editing are crossed out, and the reason says to open the file.
		for _, path := range [][]string{{"g", "h", "t"}, {"e", "h"}} {
			pressEditPath(t, t.Views().Main(), path...)
			t.ExpectToast(Contains("Open the file with Enter to work with its lines"))
			for i := 0; i < len(path)-1; i++ {
				t.Views().Menu().PressEscape()
			}
			t.Views().Main().IsFocused()
		}
		t.Views().Confirmation().IsInvisible()
	},
})

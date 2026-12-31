package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinPageCommitFolder = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A folder selected in a commit's files, with the built-in view, shows a page of the commit's files under it: Enter on a file's line selects the file there and Escape returns to the folder's page at the line it was left; the page is read-only",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("src/a.txt", notesWith("changed five", "line 15"))
		shell.UpdateFileAndAdd("other.txt", notesWith("line 5", "changed fifteen"))
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("src")).
			Press(keys.Universal.FocusMainView)
		main := t.Views().Main().
			IsFocused().
			Title(Equals("Patch")).
			Content(Contains("changed five")).
			Content(DoesNotContain("changed fifteen"))

		// Enter on a file's line selects the file in the commit's files, with its diff focused on the line.
		main.NavigateToLine(Contains("changed five")).PressEnter()
		t.Views().CommitFiles().
			SelectedLine(Contains("a.txt"))
		main.IsFocused().
			SelectedLines(Contains("changed five")).
			PressEscape()

		// Escape goes back to the folder's page, where the line was left.
		main.IsFocused().
			Content(Contains("changed five")).
			SelectedLines(Contains("changed five"))
		t.Views().CommitFiles().
			SelectedLine(Contains("src"))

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

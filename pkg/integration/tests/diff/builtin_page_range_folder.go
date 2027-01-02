package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinPageRangeFolder = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A directory of the files of a range of commits, with the built-in view, shows a page of the range's changes to the directory's files, from the parent of its first commit to its last",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("src/a.txt", notesWith("changed five", "line 15"))
		shell.Commit("second")
		shell.UpdateFileAndAdd("src/a.txt", notesWith("changed five", "changed fifteen"))
		shell.Commit("third")
		shell.UpdateFileAndAdd("other.txt", "other changed\n")
		shell.Commit("fourth")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("third")).
			Press(keys.Universal.RangeSelectDown).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			Content(Contains("a.txt")).
			Content(DoesNotContain("other.txt"))
		t.Views().CommitFiles().
			NavigateToLine(Contains("src")).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Content(Contains("changed five")).
			Content(Contains("changed fifteen")).
			Content(DoesNotContain("other changed"))
	},
})

package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinPageRootFolder = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The root of a commit's files, with the built-in view, shows a page of all the commit's files, with the name of the repository's directory as its heading",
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
		// The root is selected when the files are listed, and its page has the repository's name on top.
		t.Views().CommitFiles().
			IsFocused().
			Press(keys.Universal.FocusMainView)
		main := t.Views().Main().
			IsFocused().
			TopLines(Equals("repo")).
			Content(Contains("src/a.txt")).
			Content(Contains("other.txt"))

		// Both files are on the page, each with its change.
		main.NavigateToLine(Contains("changed five")).Content(Contains("changed five"))
		main.NavigateToLine(Contains("changed fifteen")).Content(Contains("changed fifteen"))
	},
})

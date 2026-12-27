package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CommitViewOpenFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter in the page of a reflog entry or of a range of commits opens the file among its files, and Escape returns",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       30,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		setupCommitViewReviewRepo(shell)
		shell.UpdateFileAndAdd("aaa.txt", "a1\nA2\na3\na4\n")
		shell.Commit("three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().ReflogCommits().
			Focus().
			NavigateToLine(Contains("commit: two")).
			Press(keys.Universal.FocusMainView)

		main := t.Views().Main().
			IsFocused().
			Title(Equals("Commit")).
			NavigateToLine(Contains("+ B10"))
		main.PressEnter()
		t.Views().CommitFiles().
			SelectedLine(Contains("bbb.txt"))
		main.IsFocused().
			SelectedLines(Contains("+ B10")).
			PressEscape()
		main.IsFocused().
			Title(Equals("Commit")).
			SelectedLines(Contains("+ B10")).
			PressEscape()
		t.Views().ReflogCommits().
			IsFocused()

		t.Views().Commits().
			Focus().
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.FocusMainView)
		main.IsFocused().
			Content(Contains("Showing diff for range")).
			NavigateToLine(Contains("+ a4"))
		main.PressEnter()
		t.Views().CommitFiles().
			// The files of both commits.
			Content(Contains("aaa.txt").Contains("bbb.txt")).
			SelectedLine(Contains("aaa.txt"))
		main.IsFocused().
			SelectedLines(Contains("+ a4")).
			PressEscape()
		main.IsFocused().
			Content(Contains("Showing diff for range")).
			SelectedLines(Contains("+ a4"))
	},
})

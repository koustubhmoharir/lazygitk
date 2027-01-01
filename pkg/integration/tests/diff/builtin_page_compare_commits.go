package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinPageCompareCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A folder of a comparison of two commits, with the built-in view, shows a page of the files that the comparison changes under it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("first")

		shell.UpdateFileAndAdd("src/a.txt", notesWith("changed five", "line 15"))
		shell.UpdateFileAndAdd("other.txt", "other changed\n")
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		first := t.Git().GetCommitHash("HEAD~1")
		second := t.Git().GetCommitHash("HEAD")
		t.Views().Commits().Focus().NavigateToLine(Contains("second")).Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("Compare " + second[:8] + " with commit:")).Type(first[:7]).Confirm()
		t.ExpectPopup().Menu().Title(Equals("Compare revisions"))
		t.Views().Menu().PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("src")).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Content(Contains("changed five")).
			Content(DoesNotContain("other changed"))
	},
})

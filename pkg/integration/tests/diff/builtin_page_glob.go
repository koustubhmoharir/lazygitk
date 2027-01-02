package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinPageGlob = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A glob filter on a commit's files limits the page of a directory to the files the filter leaves",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("src/b.go", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFileAndAdd("src/a.txt", notesWith("changed five", "line 15"))
		shell.UpdateFileAndAdd("src/b.go", notesWith("changed in go", "line 15"))
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			PressEnter()
		t.Views().CommitFiles().IsFocused().Press(config.Keybinding{"w"})
		t.GlobalPress(config.Keybinding{"g"})
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("*.go").Confirm()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("src")).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Content(Contains("changed in go")).
			Content(DoesNotContain("changed five"))
	},
})

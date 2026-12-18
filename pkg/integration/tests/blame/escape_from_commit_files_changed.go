package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var EscapeFromCommitFilesChanged = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A blame opened in Commit files: Enter on a line of another commit, then Escape, then Escape in the blame, returns to Commit files of the first commit as it was",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().IsFocused().NavigateToLine(Contains("│ 1 line 1"))

		t.Views().Blame().PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			Title(Contains("first"))
		t.Views().CommitFiles().PressEscape()
		t.Views().Blame().IsFocused().SelectedLine(Contains("│ 1 line 1"))

		t.Views().Blame().PressEscape()
		t.Views().CommitFiles().
			IsFocused().
			Title(Contains("second")).
			SelectedLine(Contains("notes.txt"))

		t.Views().CommitFiles().PressEscape()
		t.Views().Commits().IsFocused().
			SelectedLine(Contains("second"))
	},
})

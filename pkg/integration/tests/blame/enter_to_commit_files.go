package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var EnterToCommitFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter on a line opens the files of its commit with the blamed file selected, and Escape returns to the blame at the same line",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("bob changed five"))

		t.Views().Blame().PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			Lines(Contains("notes.txt").IsSelected())

		t.Views().CommitFiles().PressEscape()
		t.Views().Blame().
			IsFocused().
			SelectedLine(Contains("bob changed five"))
	},
})

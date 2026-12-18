package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var EscapeFromFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter and Escape any number of times from a blame opened in Files: the first Escape in the blame returns to Files with its selection",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")

		t.Views().Blame().NavigateToLine(Contains("│16 line 16")).PressEnter()
		t.Views().CommitFiles().IsFocused().PressEscape()
		t.Views().Blame().IsFocused().SelectedLine(Contains("│16 line 16"))

		t.Views().Blame().NavigateToLine(Contains("bob changed five")).PressEnter()
		t.Views().CommitFiles().IsFocused().PressEscape()
		t.Views().Blame().IsFocused().SelectedLine(Contains("bob changed five"))

		t.Views().Blame().PressEscape()
		t.Views().Files().IsFocused().
			SelectedLine(Contains("notes.txt"))
	},
})

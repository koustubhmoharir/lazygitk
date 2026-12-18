package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var EscapeFromCommitDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A blame opened from a focused commit diff: Enter, Escape, then Escape in the blame returns to that diff with its content",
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
			PressEnter()
		t.Views().Main().IsFocused().NavigateToLine(Contains("- line 5")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().IsFocused().NavigateToLine(Contains("line 15"))

		t.Views().Blame().PressEnter()
		t.Views().CommitFiles().IsFocused().Title(Contains("first"))
		t.Views().CommitFiles().PressEscape()
		t.Views().Blame().IsFocused()

		t.Views().Blame().PressEscape()
		t.Views().Main().
			IsFocused().
			Content(Contains("bob changed five"))
	},
})

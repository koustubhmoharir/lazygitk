package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var EscapeFromCommitFilesFull = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A blame opened in Commit files in full listing: Escape back from the blame of another commit restores the full listing with its selection",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("unchanged.txt", "still here\n")
		shared.SetupBlameHistory(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})
		t.Views().CommitFiles().
			IsFocused().
			Lines(Contains("▼ /"), Contains("M notes.txt"), Contains("unchanged.txt"))

		t.Views().CommitFiles().Press(config.Keybinding{"<down>"}).Press(config.Keybinding{"<down>"})
		t.Views().CommitFiles().SelectedLine(Contains("unchanged.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().IsFocused().Content(Contains("still here"))

		t.Views().Blame().PressEnter()
		t.Views().CommitFiles().IsFocused()
		t.Views().CommitFiles().PressEscape()
		t.Views().Blame().IsFocused()

		t.Views().Blame().PressEscape()
		t.Views().CommitFiles().
			IsFocused().
			Lines(Contains("▼ /"), Contains("M notes.txt"), Contains("unchanged.txt")).
			SelectedLine(Contains("unchanged.txt"))
	},
})

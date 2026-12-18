package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PreviousAfterLaterCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a line changed by a commit, after later commits inserted lines above it, blames the commit's version of the file before that commit, at the line's own place there",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("shift.txt", "a\nb\nc\nd\n")
		shell.Commit("one")
		shell.UpdateFileAndAdd("shift.txt", "a\nb\nC\nd\n")
		shell.Commit("two")
		shell.UpdateFileAndAdd("shift.txt", "p\nq\na\nb\nC\nd\n")
		shell.Commit("three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("three")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("shift.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			IsFocused().
			NavigateToLine(Contains("│5 C")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.Views().Blame().
			Title(Contains("Blame: shift.txt (")).
			Title(Contains("one")).
			SelectedLine(Contains("│3 c"))
	},
})

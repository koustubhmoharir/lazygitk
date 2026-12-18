package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PreviousOfMovedLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "With moves detected, v b on a line that another file took from a file changed in an earlier commit blames that file's version before that commit, at the line's own place there",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "k\nold one of the lines is long enough to see\nold two of the lines is long enough to see\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd("notes.txt", "k2\nThe first moved line is long enough to be followed\nThe second moved line is long enough to be followed\n")
		shell.Commit("second")
		shell.UpdateFileAndAdd("notes.txt", "k2\n")
		shell.CreateFileAndAdd("other.txt", "The first moved line is long enough to be followed\nThe second moved line is long enough to be followed\n")
		shell.Commit("third")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("third")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("other.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().IsFocused()
		t.Views().Blame().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"m"})
		t.Views().Blame().
			NavigateToLine(Contains("│1 The first")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.Views().Blame().
			Title(Contains("Blame: notes.txt (")).
			Title(Contains("first")).
			SelectedLine(Contains("│2 old one"))
	},
})

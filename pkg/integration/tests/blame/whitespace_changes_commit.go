package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var WhitespaceChangesCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d w makes the blame show the commit that last changed a line's text, not one that changed only its whitespace",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "x\nalpha  beta\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd("notes.txt", "x\nalpha beta\n")
		shell.Commit("second")
	},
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
		t.Views().Blame().
			IsFocused().
			NavigateToLine(Contains("│2 alpha"))
		t.Views().Secondary().Content(Contains("second"))

		t.Views().Blame().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"w"})

		t.Views().Blame().NavigateToLine(Contains("│2 alpha"))
		t.Views().Secondary().
			Content(Contains("first")).
			Content(DoesNotContain("second"))
	},
})

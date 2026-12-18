package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MovesChangeCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d m makes the blame show the commit that last had a moved line's text in another file, rather than the commit that added it there",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "k\nold one of the lines is long enough to see\nold two of the lines is long enough to see\n")
		shell.Commit("first")
		shell.UpdateFileAndAdd("notes.txt", "k2\nAlpha moved line is long enough to be followed\nBeta moved line is long enough to be followed\n")
		shell.Commit("second")
		shell.UpdateFileAndAdd("notes.txt", "k2\n")
		shell.CreateFileAndAdd("other.txt", "Alpha moved line is long enough to be followed\nBeta moved line is long enough to be followed\n")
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
		t.Views().Blame().
			IsFocused().
			NavigateToLine(Contains("│1 Alpha"))
		t.Views().Secondary().
			Content(Contains("third")).
			Content(DoesNotContain("second"))

		t.Views().Blame().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"m"})

		t.Views().Blame().NavigateToLine(Contains("│1 Alpha"))
		t.Views().Secondary().
			Content(Contains("second")).
			Content(DoesNotContain("third"))
	},
})

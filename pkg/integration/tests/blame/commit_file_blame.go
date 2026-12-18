package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CommitFileBlame = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a file of a commit blames the file as that commit has it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			IsFocused().
			NavigateToLine(Contains("second")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})

		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: notes.txt (")).
			Title(Contains("second")).
			Content(Contains("bob changed five")).
			Content(Contains("line 15"))
	},
})

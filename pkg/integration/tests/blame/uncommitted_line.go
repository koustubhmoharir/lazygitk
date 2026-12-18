package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var UncommittedLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A line not committed yet has no commit to open, so Enter is crossed out, and v b blames the line in HEAD's version of the file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("working fifteen"))

		t.Views().Blame().PressEnter()
		t.ExpectToast(Equals("Disabled: This line is not committed yet"))
		t.Views().Blame().IsFocused()

		t.Views().Blame().Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			Title(Contains("Blame: notes.txt (")).
			Title(Contains("second")).
			SelectedLine(Contains("line 15"))
	},
})

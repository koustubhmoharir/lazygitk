package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DiffRowVersions = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a removed row of the focused working-file diff blames the version the row shows: HEAD's, with the line it had there",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			PressEnter()
		t.Views().Main().IsFocused()

		t.Views().Main().NavigateToLine(Contains("- line 15")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			Title(Contains("Blame: notes.txt (")).
			Title(Contains("second")).
			SelectedLine(Contains("line 15"))
	},
})

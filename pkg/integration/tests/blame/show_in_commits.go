package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ShowInCommits = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "w v in the blame shows the line's commit in Commits, selected",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("bob changed five"))

		t.Views().Blame().Press(config.Keybinding{"w"})
		t.Views().Menu().Press(config.Keybinding{"v"})
		t.Views().Commits().
			IsFocused().
			SelectedLine(Contains("second"))
	},
})

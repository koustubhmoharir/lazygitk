package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var LeaveByPanel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Leaving the blame by a panel number focuses that panel, and Escape from the first blame returns to the pane it was opened from",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")

		t.Views().Blame().Press(config.Keybinding{"2"})
		t.Views().Files().IsFocused()

		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().PressEscape()
		t.Views().Files().IsFocused()
	},
})

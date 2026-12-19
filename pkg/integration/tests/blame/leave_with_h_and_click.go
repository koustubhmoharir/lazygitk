package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var LeaveWithHAndClick = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "h moves the blame cursor left and does not leave it; a click on the Files panel leaves the blame",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().
			NavigateToLine(Contains("working fifteen")).
			Press(config.Keybinding{"h"})
		t.Views().Blame().IsFocused()

		t.Views().Files().Click(1, 1)
		t.Views().Files().IsFocused()
		t.Views().Files().Content(Contains("notes.txt"))
	},
})

package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var CopyHashAndOutsideToggle = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "y h in the blame copies the line's commit hash, and the move detection toggle t d m is refused outside the blame",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.Views().Menu().Press(config.Keybinding{"m"})
		t.ExpectToast(Equals("Disabled: Only in the blame view"))
		t.Views().Menu().PressEscape()
		t.Views().Menu().PressEscape()

		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("bob changed five"))
		t.Views().Blame().Press(config.Keybinding{"y"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.ExpectClipboard(MatchesRegexp("^[0-9a-f]{40}$"))
		t.Views().Blame().IsFocused()
	},
})

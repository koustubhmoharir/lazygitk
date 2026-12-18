package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PopupKeepsBlame = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The keybindings popup opened and closed over the blame keeps the line and the blame it is in",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("bob changed five")).
			Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			Title(Contains("first")).
			SelectedLine(Contains("line 5"))
		t.Views().Blame().PressEscape()

		t.Views().Blame().NavigateToLine(Contains("working fifteen"))
		t.Views().Blame().Press(config.Keybinding{"?"})
		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Cancel()

		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: notes.txt (working file)")).
			SelectedLine(Contains("working fifteen"))
	},
})

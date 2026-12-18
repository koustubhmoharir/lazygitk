package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PreviousStepsBack = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a line blames the file before the line's commit with the line selected, and Escape steps back through the blames to the line each was left at",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("bob changed five"))

		t.Views().Blame().Press(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"b"})
		t.Views().Blame().
			Title(Contains("Blame: notes.txt (")).
			Title(Contains("first")).
			SelectedLine(Contains("line 5"))

		t.Views().Blame().PressEscape()
		t.Views().Blame().
			Title(Contains("Blame: notes.txt (working file)")).
			SelectedLine(Contains("bob changed five"))

		t.Views().Blame().PressEscape()
		t.Views().Files().IsFocused()
	},
})

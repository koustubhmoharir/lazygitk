package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var KeysChangeNothingOnDisk = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Space, x, F6 and Ctrl+S in the blame change nothing on disk or in the index",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("working fifteen"))

		t.Views().Blame().Press(config.Keybinding{" "})
		t.Views().Blame().Press(config.Keybinding{"x"})
		t.Views().Blame().Press(config.Keybinding{"<f6>"})
		t.Views().Blame().Press(config.Keybinding{"<c-s>"})

		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: notes.txt (working file)")).
			SelectedLine(Contains("working fifteen"))
		t.FileSystem().FileContent("notes.txt", Contains("working fifteen"))

		t.Views().Blame().PressEscape()
		t.Views().Files().
			IsFocused().
			Content(Contains("M notes.txt")).
			Content(DoesNotContain("MM notes.txt"))
	},
})

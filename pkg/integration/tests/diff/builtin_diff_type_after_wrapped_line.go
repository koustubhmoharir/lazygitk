package diff

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeAfterWrappedLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter below a line that wraps opens the editor on the selected line, and not on one further down",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", strings.Repeat("long ", 100)+"\nbeta\ngamma\ndelta\nepsilon\nzeta\n")
		shell.Commit("first")
		shell.UpdateFile("notes.txt", strings.Repeat("long ", 100)+"\nbeta\ngamma changed\ndelta\nepsilon\nzeta\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		// The first change is selected at first, which is the removed row, and the added row is below it.
		t.Views().Main().SelectedLines(Contains("- gamma"))
		t.Views().Main().Press(config.Keybinding{"<down>"})
		t.Views().Main().SelectedLines(Contains("+ gamma changed"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()
		t.Views().DiffEditor().Press(config.Keybinding{"Z"}).Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(strings.Repeat("long ", 100)+"\nbeta\nZgamma changed\ndelta\nepsilon\nzeta\n"))
	},
})

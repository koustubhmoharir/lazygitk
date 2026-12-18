package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLayoutByWidth = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in view of a working file is inline in the default 150 column terminal, where the pane is narrower than 140 columns, and side by side once + gives the pane the whole width; - gives the width back",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("line 5", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")

		// The pane is narrower than 140 columns, so the rows are inline: a removed and an added line
		// are two rows, and there is no bar between columns.
		t.Views().Main().
			Content(Contains("- line 15")).
			Content(Contains("+ unstaged fifteen")).
			Content(DoesNotContain("│"))

		// + gives the pane the whole width, which is 140 columns or more, so the rows are side by side.
		t.Views().Main().Press(config.Keybinding{"+"})
		t.Views().Main().
			Content(Contains("│")).
			Content(MatchesRegexp(`(?m)^15 line 15 +│15 unstaged fifteen`))

		// - gives the width back, and the rows are inline again.
		t.Views().Main().Press(config.Keybinding{"-"})
		t.Views().Main().Content(DoesNotContain("│"))
	},
})

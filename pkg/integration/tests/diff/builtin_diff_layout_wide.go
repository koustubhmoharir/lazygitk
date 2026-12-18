package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLayoutWide = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "In a pane of 140 columns or more, the built-in view of a working file is side by side by default, with the old line on the left and the new one on the right",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupWideBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("line 5", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")

		// The removed and the added line share one row, each in its own column.
		t.Views().Main().
			Content(MatchesRegexp(`(?m)^15 line 15 +│15 unstaged fifteen`)).
			Content(DoesNotContain("- line 15"))
	},
})

// setupWideBuiltinEditConfig sets up a scenario whose pane is 140 columns or more in the default
// terminal: the side panels are narrowed, so the automatic layout is side by side. The terminal is
// not made wider, since the test terminal can't draw more than 150 columns.
func setupWideBuiltinEditConfig(cfg *config.AppConfig) {
	setupBuiltinEditConfig(cfg)
	cfg.GetUserConfig().Gui.SidePanelWidth = 0.04
}

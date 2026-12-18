package diff

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLayoutCopyWrapped = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Side by side, a changed line too long for its column wraps over several screen lines, and y d on any of them copies the removed and the added line once",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		setupWideBuiltinEditConfig(cfg)
		// The clipboard is emulated by a file, so that this works on CI too.
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "before\n"+strings.Repeat("alpha ", 30)+"\nafter\n")
		shell.Commit("first")

		shell.UpdateFile("notes.txt", "before\n"+strings.Repeat("beta ", 30)+"\nafter\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")

		// The changed line is 180 columns long, so its row takes three screen lines in each column.
		t.Views().Main().
			NavigateToLine(MatchesRegexp(`(?m)^2 alpha`)).
			Press(config.Keybinding{"j"})

		pressEditPath(t, t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		// A copy that has both a removal and an addition keeps their markers, and each line once.
		t.FileSystem().FileContent("clipboard", Equals(
			"-"+strings.Repeat("alpha ", 30)+"\n+"+strings.Repeat("beta ", 30)+"\n"))
	},
})

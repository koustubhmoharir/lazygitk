package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ClickSelectsLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A click on a line of the blame selects it, and the subtitle shows its commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        220,
	Height:       55,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().OS.CopyToClipboardCmd = "printf '%s' {{text}} > clipboard"
	},
	SetupRepo: shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().SelectedLine(Contains("line 1"))
		t.Views().Blame().Subtitle(Contains("first"))

		t.Views().Blame().
			Click(2, 4).
			IsFocused().
			SelectedLine(Contains("bob changed five"))
		view := t.Views().Blame().Subtitle(Contains("second"))
		// With all three attribution columns and two digits the source
		// starts at column 43. The text on this row is "bob changed five".
		const start = 43
		view.DoubleClick(start+1, 4).Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("bob"))
		view.Click(start+4, 4).ShiftClick(start+11, 4).Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("changed"))
		view.Drag(start+12, 4, start+16, 4).Press(config.Keybinding{"<c-c>"})
		t.FileSystem().FileContent("clipboard", Equals("five"))
	},
})

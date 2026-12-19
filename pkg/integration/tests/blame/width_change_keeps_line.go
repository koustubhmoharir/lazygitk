package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var WidthChangeKeepsLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A wide blame keeps the split stable as details follow the cursor and the screen mode changes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        220,
	Height:       55,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.MainPanelSplitMode = "horizontal"
		cfg.GetUserConfig().Gui.ShowCommandLog = true
	},
	SetupRepo: shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("bob changed five"))

		// The side column shrinks when both main panes are side by side.
		// Dropping details during a reflow would start an endless resize loop.
		view := t.Views().Blame()
		checkSplit := func() {
			view.IsFocused().SelectedLine(Contains("bob changed five"))
			t.Views().Secondary().IsVisible().Content(Contains("Author: Bob <bob@example.com>"))
			t.Views().Files().HasScreenArea()
		}
		checkSplit()
		view.NavigateToLine(Contains("working fifteen"))
		t.Views().Secondary().Content(Contains("This line is not committed yet"))
		view.NavigateToLine(Contains("bob changed five"))
		checkSplit()

		view.Press(keys.Universal.NextScreenMode)
		t.ExpectScreenMode(types.SCREEN_HALF, types.SCREEN_AREA_MAIN)
		checkSplit()
		view.Press(keys.Universal.NextScreenMode)
		t.ExpectScreenMode(types.SCREEN_FULL, types.SCREEN_AREA_MAIN)
		view.IsFocused().Title(Contains("Blame: notes.txt (working file)")).
			SelectedLine(Contains("bob changed five")).Content(Contains("line 20"))
		t.Views().Files().HasNoScreenArea()
		view.Press(config.Keybinding{"-"})
		t.ExpectScreenMode(types.SCREEN_HALF, types.SCREEN_AREA_MAIN)
		checkSplit()
	},
})

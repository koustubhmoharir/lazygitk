package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var WidthChangeKeepsLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A wide blame keeps the selected line as the screen mode changes",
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

		// The blame remains a single pane throughout screen mode changes.
		view := t.Views().Blame()
		checkSinglePane := func() {
			view.IsFocused().SelectedLine(Contains("bob changed five"))
			t.Views().Secondary().IsInvisible()
			view.Subtitle(Contains("second"))
			t.Views().Files().HasScreenArea()
		}
		checkSinglePane()
		view.NavigateToLine(Contains("working fifteen"))
		view.Subtitle(DoesNotContain("second"))
		view.NavigateToLine(Contains("bob changed five"))
		checkSinglePane()

		view.Press(keys.Universal.NextScreenMode)
		t.ExpectScreenMode(types.SCREEN_HALF, types.SCREEN_AREA_MAIN)
		checkSinglePane()
		view.Press(keys.Universal.NextScreenMode)
		t.ExpectScreenMode(types.SCREEN_FULL, types.SCREEN_AREA_MAIN)
		view.IsFocused().Title(Contains("Blame: notes.txt (working file)")).
			SelectedLine(Contains("bob changed five")).Content(Contains("line 20"))
		t.Views().Files().HasNoScreenArea()
		view.Press(config.Keybinding{"-"})
		t.ExpectScreenMode(types.SCREEN_HALF, types.SCREEN_AREA_MAIN)
		checkSinglePane()
	},
})

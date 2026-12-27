package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var EnterNested = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Enter a nested submodule; x on the outer one leaves changes of the inner one",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupNestedSubmodules(shell)
		shell.UpdateFile("modules/outerSubPath/modules/innerSubPath/inner", "changed")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Submodules().Focus().
			Lines(
				Equals("outerSubName").IsSelected(),
				Equals("  - innerSubName"),
			).
			Tap(func() {
				t.Views().Main().ContainsLines(
					Contains("Name: outerSubName"),
					Contains("Path: modules/outerSubPath"),
					Contains("Url:  ../outerSubmodule"),
				)
			}).
			SelectNextItem().
			Tap(func() {
				t.Views().Main().ContainsLines(
					Contains("Name: outerSubName/innerSubName"),
					Contains("Path: modules/outerSubPath/modules/innerSubPath"),
					Contains("Url:  ../innerSubmodule"),
				)
			}).
			// enter the nested submodule
			PressEnter()

		t.ExpectToast(Equals("Opened innerSubPath"))
		t.Views().Status().Content(Contains("innerSubPath"))
		t.Views().Commits().ContainsLines(
			Contains("initial inner commit"),
		)

		t.Views().Files().PressEscape()
		t.ExpectToast(Equals("Opened repo"))
		t.Views().Status().Content(Contains("repo"))

		t.Views().Files().Focus().
			Lines(
				Contains("modules").IsSelected(),
				Contains("outerSubPath (submodule)"),
			).
			SelectNextItem().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectToast(Equals("Submodule modules/outerSubPath itself has nothing to discard; any changes are in its own submodules"))
			})
	},
})

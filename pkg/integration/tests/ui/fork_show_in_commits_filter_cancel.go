package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkShowInCommitsFilterCancel = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "w v on a branch whose tip a path filter hides asks first; Cancel changes nothing: the filter stays, and Branches keeps the focus",
	SetupConfig: func(appConfig *config.AppConfig) {
		loaded := appConfig.GetUserConfig()
		appearance := loaded.Gui
		// Replace the entire value to clear legacy-field provenance from the shared
		// compatibility config, rather than accidentally testing explicit overrides.
		*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
		loaded.Gui = appearance
		loaded.Gui.ShowRootItemInFileTree = true
		loaded.DisableStartupPopups = true
		loaded.PromptToReturnFromSubprocess = false
		loaded.Git.AutoDetectExternalChanges = false
		loaded.Git.AutoFetch = false
		loaded.Git.AutoRefresh = false
		loaded.Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		// old is a branch at m1, which master reaches. m2 is the only commit that
		// touches m2.txt, so a path filter on it hides m1 and base.
		shell.CreateFileAndAdd("base.txt", "base").
			Commit("base").
			CreateFileAndAdd("m1.txt", "m1").
			Commit("m1").
			NewBranch("old").
			Checkout("master").
			CreateFileAndAdd("m2.txt", "m2").
			Commit("m2")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("m2.txt").Confirm()
		commits.IsFocused().Lines(Contains("m2"))

		t.Views().Branches().Focus().NavigateToLine(Contains("old"))
		t.Views().Branches().Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"v"})

		t.ExpectPopup().Menu().
			Title(Equals("Show in Commits")).
			Content(Contains("The log filter hides").Contains("Filtering by m2.txt")).
			Cancel()

		// Nothing changed: the filter still shows only m2, Branches still has the
		// focus, and the filter is still in the information panel.
		t.Views().Branches().IsFocused()
		t.Views().Commits().Lines(Contains("m2"))
		t.Views().Information().Content(Contains("Filtering by 'm2.txt'"))
		t.ExpectScreenMode(types.SCREEN_NORMAL, types.SCREEN_AREA_SIDE)
	},
})

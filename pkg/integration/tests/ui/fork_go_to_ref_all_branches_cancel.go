package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkGoToRefAllBranchesCancel = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "# in Commits to a branch that only another branch reaches, then Cancel at the all-branches question: nothing changes, and Commits keeps its selection and focus",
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
		loaded.Git.Log.ShowWholeGraph = false
	},
	SetupRepo: func(shell *Shell) {
		// diverged has d1, which master does not reach.
		shell.CreateFileAndAdd("base.txt", "base").
			Commit("base").
			NewBranch("diverged").
			CreateFileAndAdd("d1.txt", "d1").
			Commit("d1").
			Checkout("master").
			CreateFileAndAdd("m1.txt", "m1").
			Commit("m1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().Press(config.Keybinding{"#"})

		t.ExpectPopup().Prompt().
			Title(Equals("Go to branch, tag or commit")).
			Type("diverged").
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Show in Commits")).
			Content(Contains("Commits shows only the current branch, which doesn't contain")).
			Cancel()

		t.Views().Commits().IsFocused().
			Lines(Contains("m1"), Contains("base")).
			SelectedLines(Contains("m1"))
		t.ExpectScreenMode(types.SCREEN_NORMAL, types.SCREEN_AREA_SIDE)
	},
})

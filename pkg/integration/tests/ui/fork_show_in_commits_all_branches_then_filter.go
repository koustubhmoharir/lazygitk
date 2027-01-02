package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkShowInCommitsAllBranchesThenFilter = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "w v on a branch that only another branch reaches, with the current branch and a path filter: asks to show all branches, then asks to remove the filter, and lands on the commit",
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
		// diverged has d1, which master does not reach, and d1 does not touch m1.txt,
		// so the path filter on m1.txt hides it as well.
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
		commits := t.Views().Commits().Focus()
		commits.Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		t.ExpectPopup().Prompt().Title(Equals("File or directory to filter by:")).Type("m1.txt").Confirm()
		commits.IsFocused().Lines(Contains("m1"))

		t.Views().Branches().Focus().NavigateToLine(Contains("diverged"))
		t.Views().Branches().Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"v"})

		// The current branch does not reach d1, so the all-branch question comes first.
		t.ExpectPopup().Menu().
			Title(Equals("Show in Commits")).
			Content(Contains("Commits shows only the current branch, which doesn't contain")).
			Confirm()

		// Then the filter still hides d1, so the filter question follows.
		t.ExpectPopup().Menu().
			Title(Equals("Show in Commits")).
			Content(Contains("The log filter hides").Contains("Filtering by m1.txt")).
			Confirm()

		commits.IsFocused().SelectedLines(Contains("d1"))
		t.Views().Information().Content(DoesNotContain("Filtering by"))
		t.ExpectScreenMode(types.SCREEN_HALF, types.SCREEN_AREA_SIDE)
	},
})

package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkShowInCommitsUnreachableMoveExisting = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Naming an existing branch from the create-branch offer asks n b's move warning, then moves it and shows the commit",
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
		loaded.Git.Log.ShowWholeGraph = true
	},
	SetupRepo: func(shell *Shell) {
		// old stays at base, which m2 does not reach. The reset moves master back to m1,
		// so m2 is named by the reflog alone.
		shell.CreateFileAndAdd("base.txt", "base").
			Commit("base").
			NewBranch("old").
			Checkout("master").
			CreateFileAndAdd("m1.txt", "m1").
			Commit("m1").
			CreateFileAndAdd("m2.txt", "m2").
			Commit("m2").
			HardReset("HEAD~1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		m2 := t.Git().GetCommitHash("HEAD@{1}")

		t.Views().ReflogCommits().Focus().NavigateToLine(Contains("m2"))
		t.Views().ReflogCommits().Press(config.Keybinding{"w"})
		t.ExpectPopup().Menu().Title(Equals("w"))
		t.Views().Menu().Press(config.Keybinding{"v"})

		t.ExpectPopup().Menu().
			Title(Equals("Show in Commits")).
			Content(Contains("is not on any branch or tag, so Commits can't show it.")).
			Confirm()

		t.ExpectPopup().Prompt().
			Title(Contains("Create or move a branch to").Contains("without checking it out")).
			Type("old").
			Confirm()

		t.ExpectPopup().Confirmation().
			Title(Equals("Move branch")).
			Content(Contains("old")).
			Confirm()

		t.Views().Commits().IsFocused().SelectedLines(Contains("m2"))
		t.ExpectScreenMode(types.SCREEN_HALF, types.SCREEN_AREA_SIDE)
		if got := t.Git().GetCommitHash("old"); got != m2 {
			t.Fail("Expected old at " + m2 + ", got " + got)
		}
	},
})

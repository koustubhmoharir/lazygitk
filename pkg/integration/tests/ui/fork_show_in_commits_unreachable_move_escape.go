package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkShowInCommitsUnreachableMoveEscape = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Escape at the move warning for an existing branch leaves it where it was, and shows nothing",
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
		base := t.Git().GetCommitHash("old")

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
			Cancel()

		// Nothing changed: Reflog still has the focus, old is still at base, and the
		// commit was not shown.
		t.Views().ReflogCommits().IsFocused()
		if got := t.Git().GetCommitHash("old"); got != base {
			t.Fail("Expected old at " + base + ", got " + got)
		}
		t.ExpectScreenMode(types.SCREEN_NORMAL, types.SCREEN_AREA_SIDE)
	},
})

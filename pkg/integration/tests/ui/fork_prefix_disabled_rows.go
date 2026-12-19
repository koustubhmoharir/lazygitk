package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkPrefixDisabledRows = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "A prefix row whose leaf has a failed precondition is crossed out with its reason: g i during a paused rebase reports why and runs nothing",
	SetupConfig: func(appConfig *config.AppConfig) {
		loaded := appConfig.GetUserConfig()
		appearance := loaded.Gui
		// Replace the entire value to clear legacy-field provenance from the shared
		// compatibility config, so the real default prefix menus are tested.
		*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
		loaded.Gui = appearance
		loaded.DisableStartupPopups = true
		loaded.PromptToReturnFromSubprocess = false
		loaded.Git.AutoDetectExternalChanges = false
		loaded.Git.AutoFetch = false
		loaded.Git.AutoRefresh = false
		loaded.Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "one\n").
			Commit("first").
			CreateFileAndAdd("other", "two\n").
			Commit("second")

		// The exec fails after the replayed commit, so the rebase stops and stays
		// in progress: g i is then unavailable.
		shell.RunCommandExpectError([]string{"git", "rebase", "--exec", "false", "HEAD~1"})
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		head := t.Git().GetCommitHash("HEAD")
		reason := "Disabled: Can't perform this action during a rebase"

		t.Views().Commits().Focus().Press(config.Keybinding{"g"})
		menu := t.ExpectPopup().Menu().Title(Equals("g"))

		// The g i row is selectable and explains the failed precondition.
		menu.Select(Contains("Start interactive rebase")).
			Tooltip(Contains(reason)).
			Confirm().
			Tap(func() {
				t.ExpectToast(Equals(reason))
			})

		// Pressing i reports the same reason, and the menu stays open.
		t.Views().Menu().Press(config.Keybinding{"i"})
		t.ExpectToast(Equals(reason))
		t.ExpectPopup().Menu().Title(Equals("g"))

		menu.Cancel()
		t.Views().Commits().IsFocused()
		if got := t.Git().GetCommitHash("HEAD"); got != head {
			t.Fail("A disabled g i moved HEAD to " + got)
		}
	},
})

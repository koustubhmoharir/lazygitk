package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkShortKeysConflicts = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Four-version conflict review, unsaved takes and navigation",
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
		shared.CreateMergeConflictFileMultiple(shell)
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.Views().Files().IsFocused().SelectedLine(Contains("UU file")).Press(config.Keybinding{"<enter>"})
		view := t.Views().MergeWorkspace().IsVisible().Content(Contains("2 unresolved").Contains("Conflict 1"))
		press := func(keys ...string) {
			for _, k := range keys {
				t.GlobalPress(config.Keybinding{k})
			}
		}
		press("]")
		view.Content(Contains("Conflict 2"))
		press("[")
		view.Content(Contains("Conflict 1"))
		press("<space>")
		view.Content(Contains("Text"))
		press("x")
		view.Content(Contains("2 unresolved"))
		press("<space>", "<alt+k>")
		view.Content(Contains("1 unresolved"))
	},
})

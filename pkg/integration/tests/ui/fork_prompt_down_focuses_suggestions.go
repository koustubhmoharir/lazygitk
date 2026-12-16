package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkPromptDownFocusesSuggestions = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "In the # prompt, Down moves into the suggestions, Up on the first suggestion returns to the prompt with its text kept, and Down does nothing when there are no suggestions",
	SetupConfig: func(appConfig *config.AppConfig) {
		loaded := appConfig.GetUserConfig()
		appearance := loaded.Gui
		// Replace the entire value to clear legacy-field provenance from the shared
		// compatibility config, rather than accidentally testing explicit overrides.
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
		shell.CreateFileAndAdd("base.txt", "base").
			Commit("base").
			NewBranchFrom("feat-a", "HEAD").
			Checkout("master").
			NewBranchFrom("feat-b", "HEAD").
			Checkout("master").
			NewBranchFrom("feat-c", "HEAD").
			Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().Press(config.Keybinding{"#"})

		t.ExpectPopup().Prompt().
			Title(Equals("Go to branch, tag or commit")).
			Type("feat").
			SuggestionLines(
				Equals("feat-a"),
				Equals("feat-b"),
				Equals("feat-c"),
			)

		// a. Down from the prompt enters the suggestions, first item selected.
		t.Views().Prompt().Press(config.Keybinding{"<down>"})
		t.Views().Suggestions().IsFocused().SelectedLineIdx(0)

		// b. Down moves within the list, and Up moves back up.
		t.Views().Suggestions().
			Press(config.Keybinding{"<down>"}).
			SelectedLineIdx(1).
			Press(keys.Universal.PrevItem).
			SelectedLineIdx(0)

		// c. Up on the first suggestion returns to the prompt, keeping its text.
		t.Views().Suggestions().Press(keys.Universal.PrevItem)
		t.Views().Prompt().IsFocused().Content(Equals("feat"))

		// d. With no matching suggestions, Down leaves focus in the prompt.
		t.ExpectPopup().Prompt().Type("zzz")
		t.Views().Suggestions().LineCount(EqualsInt(0))
		t.Views().Prompt().Press(config.Keybinding{"<down>"})
		t.Views().Prompt().IsFocused()

		// e. Cancel the prompt.
		t.ExpectPopup().Prompt().Title(Equals("Go to branch, tag or commit")).Cancel()

		t.Views().Commits().IsFocused()
	},
})

package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkGoToRefSuggestions = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "# in Commits lists local branches, then remote branches, then tags, and filters them as typed",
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
		shell.CreateFileAndAdd("base.txt", "base").
			Commit("base").
			CreateFileAndAdd("m1.txt", "m1").
			Commit("m1").
			NewBranchFrom("feat", "HEAD~1").
			Checkout("master").
			CloneIntoRemote("origin").
			RunCommand([]string{"git", "update-ref", "refs/remotes/origin/topic", "HEAD~1"}).
			CreateLightweightTag("v1", "HEAD~1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().Press(config.Keybinding{"#"})

		prompt := t.ExpectPopup().Prompt().
			Title(Equals("Go to branch, tag or commit")).
			// The local branches come first, then the remote branches, then the tags.
			SuggestionLines(
				Equals("master"),
				Equals("feat"),
				Equals("origin/master"),
				Equals("origin/feat"),
				Equals("origin/topic"),
				Equals("v1"),
			).
			Type("topic").
			SuggestionLines(Equals("origin/topic")).
			// The letters need not be next to each other.
			Clear().
			Type("tpc").
			SuggestionLines(Equals("origin/topic")).
			// Every word must match.
			Clear().
			Type("origin feat").
			SuggestionLines(Equals("origin/feat")).
			// An uppercase letter in a word makes its case count.
			Clear().
			Type("Topic")
		t.Views().Suggestions().LineCount(EqualsInt(0))
		prompt.Cancel()

		t.Views().Commits().IsFocused()
	},
})

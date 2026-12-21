package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkActionsKeepFocus = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default keys: successful checkout, undo, tag checkout and stash apply keep focus in the pane where the action started",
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
		shell.CreateFileAndAdd("file", "original\n").Commit("one")
		shell.EmptyCommit("two").
			EmptyCommit("three")

		// A newer commit on another branch, above master's head. The log shows it
		// above HEAD, so the cursor after a checkout must not land on it.
		shell.NewBranch("ahead").
			EmptyCommit("ahead commit").
			Checkout("master")

		// A tag on an older commit than master's head.
		shell.CreateLightweightTag("v1", "HEAD~1")

		// A stash of a tracked file. Every commit has file "original", so the
		// stash applies cleanly on any commit this test checks out.
		shell.UpdateFile("file", "stashed\n").
			Stash("stash one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// 1. In Commits, s c on an older commit creates a named branch there. The
		// Commits pane keeps focus after the checkout.
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("two")).
			Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("s"))
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().
			Title(Contains("Local branch name for checkout at")).
			Type("keep-commits").
			Confirm()

		t.Git().CurrentBranchName("keep-commits")
		t.Views().Commits().
			IsFocused().
			SelectedLine(Contains("two"))

		// 2. Undo the checkout from Commits. Focus stays in Commits.
		// The fork's reflog undo is the z prefix menu's u key, not Universal.Undo.
		t.Views().Commits().Press(config.Keybinding{"z"})
		t.ExpectPopup().Menu().Title(Equals("z"))
		t.Views().Menu().Press(config.Keybinding{"u"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Undo")).
			Content(Contains("Check out 'master'?")).
			Confirm()

		t.Git().CurrentBranchName("master")
		t.Views().Commits().IsFocused()

		// 3. In Tags, s c on the tag opens the named-checkout prompt for the tag's
		// commit. Focus stays in Tags after the checkout.
		t.Views().Tags().
			Focus().
			NavigateToLine(Contains("v1")).
			Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("s"))
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().
			Title(Contains("Local branch name for checkout at")).
			Type("keep-tags").
			Confirm()

		t.Git().CurrentBranchName("keep-tags")
		t.Views().Tags().IsFocused()

		// 4. In Stash, g s a applies the stash. Focus stays in Stash, and the
		// stash entry stays because apply does not pop it.
		t.Views().Stash().
			Focus().
			Lines(
				Contains("stash one").IsSelected(),
			).
			Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("g s"))
		t.Views().Menu().Press(config.Keybinding{"a"})

		t.ExpectPopup().Confirmation().
			Title(Equals("Stash apply")).
			Content(Contains("Are you sure you want to apply this stash entry?")).
			Confirm()

		t.Views().Stash().IsFocused()
		t.Views().Files().Content(Contains("file"))
		t.Views().Stash().Lines(
			Contains("stash one"),
		)
	},
})

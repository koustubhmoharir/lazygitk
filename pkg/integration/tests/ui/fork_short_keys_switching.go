package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ForkShortKeysSwitching = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default switching keys: s c switches to a branch and back, Enter in Worktrees shows a linked worktree's commits without switching and Space does not, and g s a applies a stash and keeps it",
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
		shell.CreateFileAndAdd("file", "original\n").Commit("first")

		// A linked worktree on a branch that has a commit master lacks.
		shell.NewBranch("linked").
			EmptyCommit("linked commit").
			Checkout("master")
		shell.AddWorktreeCheckout("linked", "../linked-worktree")

		// A branch that s c in Branches checks out, and back to master.
		shell.NewBranch("feature").
			Checkout("master")

		// A stash of a tracked file, made on master so it applies cleanly there.
		shell.UpdateFile("file", "stashed\n").
			Stash("stash one")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		// Opens the real default prefix menu for the first key, then picks the
		// continuation key from the visible menu.
		chord := func(view *ViewDriver, title string, keys ...string) {
			view.Press(config.Keybinding{keys[0]})
			t.ExpectPopup().Menu().Title(Equals(title))
			for _, key := range keys[1:] {
				t.Views().Menu().Press(config.Keybinding{key})
			}
		}

		// 1. In Branches, s c checks out the selected branch, and s c on master
		// returns to it.
		t.Views().Files().IsFocused()
		chord(t.Views().Branches().Focus().NavigateToLine(Contains("feature")), "s", "s", "c")
		t.Git().CurrentBranchName("feature")

		chord(t.Views().Branches().Focus().NavigateToLine(Contains("master")), "s", "s", "c")
		t.Git().CurrentBranchName("master")

		// 2. Enter in Worktrees shows the linked worktree's commits without switching.
		worktrees := t.Views().Worktrees()
		worktrees.
			Focus().
			Lines(
				Contains("(main worktree)").IsSelected(),
				Contains("linked-worktree"),
			).
			NavigateToLine(Contains("linked-worktree")).
			PressEnter()
		t.Views().SubCommits().
			IsFocused().
			Content(Contains("linked commit"))
		t.Views().Status().Content(DoesNotContain("linked-worktree"))
		t.Git().CurrentBranchName("master")

		// Escape returns to Worktrees.
		t.Views().SubCommits().PressEscape()
		t.Views().Worktrees().IsFocused()

		// Space does not show the commits.
		t.Views().Worktrees().
			Press(config.Keybinding{"<space>"})
		t.Views().SubCommits().IsInvisible()
		t.Views().Worktrees().IsFocused()

		// 3. g s a applies the stash: the change returns to Files and the stash
		// entry stays, because apply does not pop it.
		t.Views().Files().Content(DoesNotContain("file"))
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
			Title(Equals("Apply the stash?")).
			Content(Contains("The changes of stash@{0} On master: stash one will be added to your files.")).
			Confirm()

		t.Views().Files().Content(Contains("file"))
		t.Views().Stash().Lines(
			Contains("stash one"),
		)
	},
})

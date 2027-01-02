package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Crud = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "From the worktrees view, add a work tree, switch to it, switch back, and remove it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.CreateFileAndAdd("README.md", "hello world")
		shell.Commit("initial commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Lines(
				Contains("mybranch"),
			)

		t.Views().Status().
			Lines(
				Contains("repo → mybranch"),
			)

		t.Views().Worktrees().
			Focus().
			Lines(
				Contains("(main worktree)"),
			).
			Press(keys.Universal.New).
			Tap(func() {
				// a name that isn't an existing branch creates a new branch off
				// the current one
				t.ExpectPopup().Prompt().
					Title(Equals("Branch for the new worktree (a new name creates a branch):")).
					Type("newbranch").
					Confirm()

				t.ExpectPopup().Menu().
					Title(Equals("Where should the worktree be?")).
					Select(Contains("Another directory…")).
					Confirm()

				t.ExpectPopup().Prompt().
					Title(Equals("New worktree directory path:")).
					Clear().
					Type("../linked-worktree").
					Confirm()
				t.ExpectToast(Equals("Opened repo"))
			}).
			Lines(
				Contains("linked-worktree").IsSelected(),
				Contains("(main worktree)"),
			).
			// confirm we're still in the same view
			IsFocused()

		// status panel includes the worktree if it's a linked worktree
		t.Views().Status().
			Lines(
				Contains("repo(linked-worktree) → newbranch"),
			)

		t.Views().Branches().
			Lines(
				Contains("newbranch"),
				Contains("mybranch"),
			)

		t.Views().Worktrees().
			// confirm we can't remove the current worktree
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Alert().
					Title(Equals("Error")).
					Content(Equals("The current worktree can't be removed. Switch to another one first.")).
					Confirm()
			}).
			// confirm we cannot remove the main worktree
			NavigateToLine(Contains("(main worktree)")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Alert().
					Title(Equals("Error")).
					Content(Equals("The main worktree can't be removed.")).
					Confirm()
			}).
			// switch back to main worktree
			Press(keys.Universal.Select).
			Tap(func() {
				t.ExpectToast(Equals("Opened repo"))
			}).
			Lines(
				Contains("(main worktree)").IsSelected(),
				Contains("linked-worktree"),
			)

		t.Views().Branches().
			Lines(
				Contains("mybranch"),
				Contains("newbranch"),
			)

		t.Views().Worktrees().
			// remove linked worktree
			NavigateToLine(Contains("linked-worktree")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Remove the worktree linked-worktree?")).
					Select(MatchesRegexp("Remove worktree$")).
					Confirm()
			}).
			Lines(
				Contains("(main worktree)").IsSelected(),
			)
	},
})

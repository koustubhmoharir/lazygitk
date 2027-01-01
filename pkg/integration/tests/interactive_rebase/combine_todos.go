package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CombineTodos = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "In a paused rebase, Space selects two pending commits that are not adjacent, g c edits the todo list only, the update-ref between them is named in the review, and the combined commit is applied when the rebase reaches it",
	SetupConfig: func(appConfig *config.AppConfig) {
		loaded := appConfig.GetUserConfig()
		appearance := loaded.Gui
		*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
		loaded.Gui = appearance
		loaded.DisableStartupPopups = true
		loaded.PromptToReturnFromSubprocess = false
		loaded.Git.AutoDetectExternalChanges = false
		loaded.Git.Log.ShowGraph = "never"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(5)
		// feature sits on commit-03, a pending commit, so its update-ref todo follows commit-03.
		shell.RunCommand([]string{"git", "branch", "feature", "HEAD~2"}).
			SetConfig("rebase.updateRefs", "true")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		commits := t.Views().Commits()
		commits.Focus().NavigateToLine(Contains("commit-02"))
		startCombineTodosRebase(t)

		// The default log lists the rebased branch's old commits under Commits as well, so only
		// the pending section is checked, and rows are matched by their action.
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-05"),
			Contains("pick").Contains("commit-04"),
			Contains("update-ref").Contains("feature"),
			Contains("pick").Contains("commit-03"),
			Contains("─── Commits"),
		)

		commits.NavigateToLine(Contains("pick").Contains("commit-03")).
			Press(keys.Universal.Select).
			NavigateToLine(Contains("pick").Contains("commit-05")).
			Press(keys.Universal.Select)

		commits.IsFocused().Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"c"})

		t.ExpectPopup().Confirmation().
			Title(Equals("Combine commits")).
			Content(Contains("Combine 2 commits into one?").
				Contains("commit-03").
				Contains("commit-05").
				Contains("These branches will contain the combined changes:").
				Contains("feature")).
			Confirm()

		t.ExpectPopup().CommitMessagePanel().
			InitialText(Equals("commit-03")).
			Clear().
			Type("combined subject").
			Confirm()

		// The combined pick takes the place of commit-03, commit-05 follows it as a fixup, and
		// commit-04 and the update-ref keep their order. The cursor is on the combined row.
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-04"),
			Contains("update-ref").Contains("feature"),
			Contains("fixup").Contains("commit-05"),
			Contains("combined subject").IsSelected(),
			Contains("─── Commits"),
		)

		continueCombineTodosRebase(t)

		// The combined commit is applied with the changes of commit-03 and commit-05, and feature
		// follows it, as the update-ref todo was not moved away from the combined commit.
		commits.TopLines(
			Contains("commit-04"),
			Contains("combined subject"),
			Contains("commit-02"),
			Contains("commit-01"),
		)
		t.Git().SameCommitAs("feature", "HEAD~1")
	},
})

// startCombineTodosRebase starts an interactive rebase from the commit under the cursor with the
// default keys: g i opens the start menu, which the shared helper does not use.
func startCombineTodosRebase(t *TestDriver) {
	t.Views().Commits().IsFocused().Press(config.Keybinding{"g"})
	t.ExpectPopup().Menu().Title(Equals("g"))
	t.Views().Menu().Press(config.Keybinding{"i"})
	t.ExpectPopup().Menu().
		Title(Equals("Start interactive rebase")).
		Select(Contains("From the selected commit")).
		Confirm()
}

// continueCombineTodosRebase continues the rebase with the default keys, c c.
func continueCombineTodosRebase(t *TestDriver) {
	t.Views().Commits().IsFocused().Press(config.Keybinding{"c"})
	t.ExpectPopup().Menu().Title(Equals("c"))
	t.Views().Menu().Press(config.Keybinding{"c"})
}

package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

var CombineTodosRefusals = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "g c refuses a selection with a commit that was already replayed, and one with an edit todo, before asking anything",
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
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Before the rebase, HEAD~1 is commit-04, a pending commit.
		commit04 := utils.ShortHash(t.Git().GetCommitHash("HEAD~1"))

		commits := t.Views().Commits()
		commits.Focus().NavigateToLine(Contains("commit-02"))
		startCombineTodosRebase(t)

		// commit-02 is the paused commit, which the rebase has already replayed.
		commits.Press(keys.Universal.Select).
			NavigateToLine(Contains("pick").Contains("commit-04")).
			Press(keys.Universal.Select)
		commits.IsFocused().Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("Already applied by the rebase, so it can't be combined now.").
				Contains("Combine it after the rebase is finished:")).
			Confirm()

		// Clear the selection by toggling both commits off.
		commits.NavigateToLine(Contains("commit-02")).
			Press(keys.Universal.Select).
			NavigateToLine(Contains("pick").Contains("commit-04")).
			Press(keys.Universal.Select)

		// Set commit-04 to edit. Combining it with commit-03 is refused before any question,
		// and the todo list stays as it is.
		commits.NavigateToLine(Contains("pick").Contains("commit-04")).
			Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"e"})
		t.ExpectPopup().Menu().Title(Equals("g e"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-05"),
			Contains("edit").Contains("commit-04").IsSelected(),
			Contains("pick").Contains("commit-03"),
			Contains("─── Commits"),
		)
		commits.NavigateToLine(Contains("pick").Contains("commit-03")).
			Press(keys.Universal.Select).
			NavigateToLine(Contains("edit").Contains("commit-04")).
			Press(keys.Universal.Select)
		commits.IsFocused().Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Equals("Commit " + commit04 + " is set to edit, which can't be combined. Set it back with g r p first.")).
			Confirm()

		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-05"),
			Contains("edit").Contains("commit-04"),
			Contains("pick").Contains("commit-03"),
			Contains("─── Commits"),
		)
	},
})

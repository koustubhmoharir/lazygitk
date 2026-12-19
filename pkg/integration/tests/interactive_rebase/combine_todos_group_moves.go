package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CombineTodosGroupMoves = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "A combined pick moves with its fixups, < and > move the whole group, Delete on a fixup drops only that row, g r p makes it a pick again, and Delete on the head drops the whole group",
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
		commits := t.Views().Commits()
		commits.Focus().NavigateToLine(Contains("commit-02"))
		startCombineTodosRebase(t)

		commits.NavigateToLine(Contains("pick").Contains("commit-03")).
			Press(keys.Universal.Select).
			NavigateToLine(Contains("pick").Contains("commit-05")).
			Press(keys.Universal.Select)
		commits.IsFocused().Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Confirmation().Title(Equals("Review commit combination")).Content(Contains("Selected commits, oldest first:")).Confirm()
		t.ExpectPopup().CommitMessagePanel().
			InitialText(Contains("commit-03")).
			Clear().
			Type("combined subject").
			Confirm()

		// The group is the combined pick with its fixup of commit-05, and it sits below commit-04.
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-04"),
			Contains("fixup").Contains("commit-05"),
			Contains("combined subject").IsSelected(),
			Contains("─── Commits"),
		)

		// < moves the group up past commit-04, as a whole, and the cursor stays on the combined row.
		commits.IsFocused().Press(config.Keybinding{"<"})
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("fixup").Contains("commit-05"),
			Contains("combined subject").IsSelected(),
			Contains("pick").Contains("commit-04"),
			Contains("─── Commits"),
		)
		commits.Press(config.Keybinding{"<"})
		t.ExpectToast(Contains("Disabled: Cannot move any further"))

		// > moves the group back down.
		commits.Press(config.Keybinding{">"})
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-04"),
			Contains("fixup").Contains("commit-05"),
			Contains("combined subject").IsSelected(),
			Contains("─── Commits"),
		)

		// Delete on the fixup drops only that row.
		commits.NavigateToLine(Contains("fixup").Contains("commit-05")).
			Press(config.Keybinding{"<delete>"})
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-04"),
			Contains("drop").Contains("commit-05").IsSelected(),
			Contains("combined subject"),
			Contains("─── Commits"),
		)

		// g r p makes the row an ordinary pick again.
		commits.IsFocused().Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"r"})
		t.ExpectPopup().Menu().Title(Equals("g r"))
		t.Views().Menu().Press(config.Keybinding{"p"})
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-04"),
			Contains("pick").Contains("commit-05").IsSelected(),
			Contains("combined subject"),
			Contains("─── Commits"),
		)

		// Combine the two picks again. The combined commit is the oldest, so it stays the head, with
		// commit-05 as its fixup.
		commits.IsFocused().Press(keys.Universal.Select).
			NavigateToLine(Contains("combined subject")).
			Press(keys.Universal.Select)
		commits.IsFocused().Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"c"})
		t.ExpectPopup().Confirmation().Title(Equals("Review commit combination")).Content(Contains("Selected commits, oldest first:")).Confirm()
		t.ExpectPopup().CommitMessagePanel().
			InitialText(Contains("combined subject")).
			Clear().
			Type("second combined").
			Confirm()

		// Delete on the head drops the head and its fixup together.
		commits.NavigateToLine(Contains("second combined")).
			Press(config.Keybinding{"<delete>"})
		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-04"),
			Contains("drop").Contains("commit-05"),
			Contains("drop").Contains("second combined").IsSelected(),
			Contains("─── Commits"),
		)
	},
})

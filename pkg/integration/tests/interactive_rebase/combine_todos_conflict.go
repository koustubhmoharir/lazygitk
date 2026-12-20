package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CombineTodosConflict = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "A combine whose fixup conflicts stops the rebase on continue: the conflict is solved once, the rebase finishes, and the combined message is kept",
	SetupConfig: func(appConfig *config.AppConfig) {
		loaded := appConfig.GetUserConfig()
		appearance := loaded.Gui
		*loaded = *config.GetDefaultConfigForPlatform(config.KeybindingPlatform())
		loaded.Gui = appearance
		loaded.DisableStartupPopups = true
		loaded.PromptToReturnFromSubprocess = false
		loaded.Git.AutoDetectExternalChanges = false
		loaded.Git.Log.ShowGraph = "never"
		// Off by default in the fork; with it, resolving the conflict offers to continue.
		loaded.Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		// The fixup of commit-05 changes "four" to "five", but the combined commit holds "three",
		// so the fixup conflicts. commit-04's change from "three" to "four" applies after the
		// conflict is solved with "three".
		shell.CreateFileAndAdd("shared.txt", "one\n").Commit("commit-01")
		shell.CreateFileAndAdd("shared.txt", "two\n").Commit("commit-02")
		shell.CreateFileAndAdd("shared.txt", "three\n").Commit("commit-03")
		shell.CreateFileAndAdd("shared.txt", "four\n").Commit("commit-04")
		shell.CreateFileAndAdd("shared.txt", "five\n").Commit("commit-05")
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

		commits.TopLines(
			Contains("─── Pending rebase todos"),
			Contains("pick").Contains("commit-04"),
			Contains("fixup").Contains("commit-05"),
			Contains("combined subject").IsSelected(),
			Contains("─── Commits"),
		)

		// Nothing is applied until the rebase gets there: continuing stops on the fixup.
		continueCombineTodosRebase(t)
		t.Common().AcknowledgeConflicts()

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU shared.txt"),
			).
			PressEnter()

		// The first side of the conflict is the combined commit's "three", which is the choice that
		// lets commit-04 apply cleanly afterwards.
		t.Views().MergeWorkspace().IsVisible().Content(Contains("Unresolved"))
		for _, key := range []string{"x", "j", "<c-s>", "<esc>"} {
			t.GlobalPress(config.Keybinding{key})
		}
		t.Views().MergeWorkspace().IsInvisible()

		t.Common().ContinueOnConflictsResolved("rebase")

		commits.TopLines(
			Contains("commit-04"),
			Contains("combined subject"),
			Contains("commit-02"),
			Contains("commit-01"),
		)
		t.FileSystem().FileContent("shared.txt", Equals("four\n"))
	},
})

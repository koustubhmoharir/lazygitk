package cherry_pick

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var NoCommitConflict = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Cherry-pick without committing stops on a conflict with nothing to continue: the conflict is resolved and committed as usual",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("file.txt", "base\n").Commit("base").
			NewBranch("source").
			CreateFileAndAdd("file.txt", "source\n").Commit("source change").
			Checkout("master").
			CreateFileAndAdd("file.txt", "master\n").Commit("master change")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		masterOID := t.Git().GetCommitHash("master")
		sourceOID := t.Git().GetCommitHash("source")

		commits := t.Views().Commits().Focus()
		commits.NavigateToLine(Contains("source change"))
		commits.Press(config.Keybinding{"c"})
		t.ExpectPopup().Menu().Title(Equals("c"))
		t.Views().Menu().Press(config.Keybinding{"n"})
		t.ExpectPopup().Alert().
			Title(Equals("Cherry-pick without committing")).
			Content(Contains(fmt.Sprintf("Current destination: refs/heads/master at %s\n\nCherry-pick these commits in this order:\n%s",
				masterOID, CherryPickReviewRow(1, sourceOID, "source change")))).
			Confirm()

		// The pick stops on the conflict. Nothing is left to continue, so the alert says to resolve and commit.
		t.ExpectPopup().Alert().
			Title(Equals("Conflict")).
			Content(Contains(fmt.Sprintf("%s source change has conflicts. Resolve them and commit as usual.", sourceOID[:8]))).
			Confirm()

		// Files has unmerged files now, so the same command is unavailable, and it isn't Git that says so.
		t.Views().Files().IsFocused().Lines(Equals("UU file.txt").IsSelected())
		commits.Focus().Press(config.Keybinding{"c"})
		t.Views().Menu().Press(config.Keybinding{"n"})
		t.ExpectToast(Contains("Resolve the conflicts first."))
		t.ExpectPopup().Menu().Title(Equals("c")).Cancel()

		// The merge editor resolves and stages the file, and c commits instead of continuing.
		t.Views().Files().Focus().PressEnter()
		t.Views().MergeWorkspace().IsFocused()
		shared.TakeIncomingMergeConflict(t)
		t.GlobalPress(config.Keybinding{"<esc>"})
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Select(Contains("→ Save")).
			Confirm()
		t.Views().Files().
			IsFocused().
			Lines(Equals("M  file.txt")).
			Press(config.Keybinding{"c"})
		t.ExpectPopup().CommitMessagePanel().
			Type("resolved").
			Confirm()

		t.Views().Files().IsEmpty()
		t.Views().Commits().TopLines(
			Contains("resolved"),
			Contains("master change"),
		)
		t.FileSystem().FileContent("file.txt", Equals("source\n"))
	},
})

package commit

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RevertNoCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Revert a commit without committing: the reverted changes are staged, and no revert commit is made",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.
			CreateFileAndAdd("base.txt", "base\n").Commit("base").
			CreateFileAndAdd("one.txt", "one\n").Commit("add one").
			CreateFileAndAdd("two.txt", "two\n").Commit("add two")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		headOID := t.Git().GetCommitHash("master")

		commits := t.Views().Commits().Focus()
		commits.NavigateToLine(Contains("add two"))
		commits.Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"v"})
		t.ExpectPopup().Menu().Title(Equals("g v"))
		t.Views().Menu().Press(config.Keybinding{"n"})

		t.ExpectPopup().Confirmation().
			Title(Equals("Revert without committing")).
			Content(Contains(fmt.Sprintf("Revert these commits in this order:\n1. %s add two\n\nThe changes will be staged, not committed.", headOID))).
			Confirm()

		t.ExpectToast(Equals("The changes are staged"))

		commits.TopLines(Contains("add two"))
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("two.txt"),
			)
		t.Views().Status().Content(DoesNotContain("reverting"))
	},
})

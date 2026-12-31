package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AmendCommitWithConflict = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Amends a staged file to a commit, causing a conflict there.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "1\n").Commit("one")
		shell.UpdateFileAndAdd("file", "1\n2\n").Commit("two")
		shell.UpdateFileAndAdd("file", "1\n2\n3\n").Commit("three")
		shell.UpdateFileAndAdd("file", "1\n2\n4\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("three"),
				Contains("two"),
				Contains("one"),
			).
			NavigateToLine(Contains("two")).
			Press(keys.Commits.AmendToCommit).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Amend commit")).
					Content(Contains("with the staged changes?")).
					Confirm()
				t.Common().AcknowledgeConflicts()
			}).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("pick").Contains("three"),
				Contains("fixup").Contains("<-- CONFLICT --- fixup! two").IsSelected(),
				Contains("─── Commits"),
				Contains("two"),
				Contains("one"),
			)

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file"),
			)

		t.FileSystem().FileContent("file", Contains("2\n<<<<<<< HEAD\n").Contains("=======\n4\n>>>>>>>"))
		// pick "4", the incoming side
		t.Common().TakeConflictedFileSide(keys.Universal.Remove, "file", "k")

		t.Common().ContinueOnConflictsResolved("rebase")

		t.Common().AcknowledgeConflicts()

		t.Views().Commits().
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("<-- CONFLICT --- three").IsSelected(),
				Contains("─── Commits"),
				Contains("two"),
				Contains("one"),
			)
	},
})

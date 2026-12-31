package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var SwapInRebaseWithConflictAndEdit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Via an edit-triggered rebase, swap two commits, causing a conflict, then edit the commit that will conflict.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("myfile", "one")
		shell.Commit("commit one")
		shell.UpdateFileAndAdd("myfile", "two")
		shell.Commit("commit two")
		shell.UpdateFileAndAdd("myfile", "three")
		shell.Commit("commit three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit three").IsSelected(),
				Contains("commit two"),
				Contains("commit one"),
			).
			NavigateToLine(Contains("commit one")).
			Tap(func() {
				t.Common().StartInteractiveRebaseFromSelection()
			}).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("commit three"),
				Contains("commit two"),
				Contains("─── Commits"),
				Contains("commit one").IsSelected(),
			).
			NavigateToLine(Contains("commit two")).
			Press(keys.Commits.MoveUpCommit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("commit two").IsSelected(),
				Contains("commit three"),
				Contains("─── Commits"),
				Contains("commit one"),
			).
			NavigateToLine(Contains("commit three")).
			Press(keys.Universal.Edit).
			SelectPreviousItem().
			Tap(func() {
				t.Common().ContinueRebase()
			})

		handleConflictsFromSwap(t, keys, "edit", true)
	},
})

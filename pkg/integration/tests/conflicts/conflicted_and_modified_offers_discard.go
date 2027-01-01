package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ConflictedAndModifiedOffersDiscard = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x on a selection of a conflicted file and a changed file offers discard, which says what happens to the conflicted file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ShowFileTree = false
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("conflicted", "1\n").CreateFileAndAdd("other", "1\n").Commit("base")
		shell.NewBranch("incoming")
		shell.UpdateFileAndAdd("conflicted", "incoming\n").Commit("incoming")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("conflicted", "current\n").Commit("current")
		shell.RunCommandExpectError([]string{"git", "merge", "incoming"})
		shell.UpdateFile("other", "changed\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A merge shows only the conflicted files, so show all of them to select a modified file too.
		t.Views().Files().
			IsFocused().
			Press(keys.Files.OpenStatusFilter).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Show which files?")).
					Select(Contains("Show all files")).
					Confirm()
			})

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("UU conflicted").IsSelected(),
				Equals(" M other"),
			).
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			Press(keys.Universal.Remove)

		t.ExpectPopup().Menu().
			Title(Equals("Discard changes")).
			Content(Contains("1 conflicted file will go back to the version of")).
			Cancel()

		t.Views().Files().
			Lines(
				Equals("UU conflicted"),
				Equals(" M other"),
			)
	},
})

package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var TakeSideModifyDeleteBothWays = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A file modified on one side and deleted on the other is resolved by deleting it, or by taking the modified version, in either direction",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ShowFileTree = false
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("gone-in-incoming", "base\n").CreateFileAndAdd("gone-in-current", "base\n").Commit("base")
		shell.NewBranch("incoming")
		shell.DeleteFileAndAdd("gone-in-incoming").UpdateFileAndAdd("gone-in-current", "incoming\n").Commit("incoming")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("gone-in-incoming", "current\n").DeleteFileAndAdd("gone-in-current").Commit("current")
		shell.RunCommandExpectError([]string{"git", "merge", "incoming"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Common().PretendMergeOrRebaseStartedInLazygit()

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("DU gone-in-current").IsSelected(),
				Equals("UD gone-in-incoming"),
			).
			NavigateToLine(Contains("gone-in-incoming")).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Menu().
			Title(Equals("Resolve gone-in-incoming")).
			ContainsLines(
				Contains("Use the version of master"),
				Contains("Delete the file, as incoming did"),
			).
			Select(Contains("Delete the file, as incoming did")).
			Confirm()

		t.Views().Files().
			NavigateToLine(Contains("gone-in-current")).
			Press(keys.Universal.Remove)

		// The current side deleted this file, so its item deletes it, and the incoming item keeps it.
		t.ExpectPopup().Menu().
			Title(Equals("Resolve gone-in-current")).
			ContainsLines(
				Contains("Delete the file, as master did"),
				Contains("Use the version of incoming"),
			).
			Select(Contains("Use the version of incoming")).
			Confirm()

		t.Common().ContinueOnConflictsResolved("merge")

		t.Views().Files().IsEmpty()

		t.FileSystem().
			PathNotPresent("gone-in-incoming").
			FileContent("gone-in-current", Equals("incoming\n"))
	},
})

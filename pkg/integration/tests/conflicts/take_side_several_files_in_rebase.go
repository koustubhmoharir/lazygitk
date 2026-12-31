package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var TakeSideSeveralFilesInRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x on several conflicted files of a rebase takes the incoming commit's versions, named by its subject, and then asks to continue",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.ShowFileTree = false
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("a", "1\n").CreateFileAndAdd("b", "1\n").Commit("base")
		shell.NewBranch("topic")
		shell.UpdateFileAndAdd("a", "topic\n").UpdateFileAndAdd("b", "topic\n").Commit("first topic change")
		shell.CreateFileAndAdd("c", "c\n").Commit("second topic change")
		shell.Checkout("master")
		shell.UpdateFileAndAdd("a", "main\n").UpdateFileAndAdd("b", "main\n").Commit("main change")
		shell.Checkout("topic")
		shell.RunCommandExpectError([]string{"git", "rebase", "master"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Common().PretendMergeOrRebaseStartedInLazygit()

		t.Views().Files().
			IsFocused().
			Lines(
				Equals("UU a").IsSelected(),
				Equals("UU b"),
			).
			Press(keys.Universal.ToggleRangeSelect).
			SelectNextItem().
			Press(keys.Universal.Remove)

		// The rebase stopped on the commit being applied, which has no branch, so it is named by its subject.
		t.ExpectPopup().Menu().
			Title(Equals("Resolve 2 conflicted files")).
			ContainsLines(
				Contains("Use the version of master"),
				Contains(`"first topic change"`),
			).
			Select(Contains(`"first topic change"`)).
			Confirm()

		t.Common().ContinueOnConflictsResolved("rebase")

		t.Views().Files().IsEmpty()

		t.FileSystem().
			FileContent("a", Equals("topic\n")).
			FileContent("b", Equals("topic\n")).
			FileContent("c", Equals("c\n"))
	},
})

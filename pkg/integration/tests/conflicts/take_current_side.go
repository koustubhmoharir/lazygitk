package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

func takeSideTestData() (original, current, incoming string) {
	original = `
1
2
3
4
5
6
`
	current = `
1
2
3
4
5a
6
`
	incoming = `
1b
2
3
4
5b
6
`
	return original, current, incoming
}

var TakeCurrentSide = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x on a conflicted text file takes the whole file from the current side, and asks to continue once it is resolved",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		original, current, incoming := takeSideTestData()
		shared.CreateMergeConflictFileForTakeSideTests(shell, original, current, incoming)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		_, current, _ := takeSideTestData()

		t.Common().PretendMergeOrRebaseStartedInLazygit()

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("file").IsSelected(),
			).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Menu().
			Title(Equals("Resolve file")).
			ContainsLines(
				Contains("Use the version of current-change-branch"),
				Contains("Use the version of incoming-change-branch"),
				Contains("Resolve in the merge editor"),
			).
			Select(Contains("Use the version of current-change-branch")).
			Confirm()

		t.Common().ContinueOnConflictsResolved("merge")

		t.Views().Files().IsEmpty()

		t.FileSystem().FileContent("file", Equals(current))
	},
})

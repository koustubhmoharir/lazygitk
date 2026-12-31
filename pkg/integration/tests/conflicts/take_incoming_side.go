package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var TakeIncomingSide = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x k typed quickly on a conflicted file takes the whole file from the incoming side",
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
		_, _, incoming := takeSideTestData()

		t.Common().PretendMergeOrRebaseStartedInLazygit()

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("file").IsSelected(),
			).
			PressRapidly(keys.Universal.Remove, config.Keybinding{"k"})

		t.Common().ContinueOnConflictsResolved("merge")

		t.Views().Files().IsEmpty()

		t.FileSystem().FileContent("file", Equals(incoming))
	},
})

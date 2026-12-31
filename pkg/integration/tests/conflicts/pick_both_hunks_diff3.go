package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PickBothHunksDiff3 = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Take both sides of a conflict rendered in the diff3 style in the merge editor; the common ancestor must not be included",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.SetConfig("merge.conflictStyle", "diff3")
		shared.CreateMergeConflictFile(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Common().PretendMergeOrRebaseStartedInLazygit()

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("UU file").IsSelected(),
			).
			PressEnter()

		t.Views().MergeWorkspace().
			IsFocused().
			// the diff3 style renders the common ancestor between the two changes
			Content(Contains("Original"))

		// x J takes the current side, then the incoming side
		t.Common().ResolveInMergeEditor("x", "J")

		t.Common().ContinueOnConflictsResolved("merge")

		t.Views().Files().IsEmpty()

		t.FileSystem().FileContent("file",
			Equals("\nThis\nIs\nThe\nFirst Change\nSecond Change\nFile\n"))
	},
})

package conflicts

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var TakeSideAsksWhenEdited = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Taking a side of a file that was edited since the conflict asks first, and cancelling keeps the edits",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		original, current, incoming := takeSideTestData()
		shared.CreateMergeConflictFileForTakeSideTests(shell, original, current, incoming)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Common().PretendMergeOrRebaseStartedInLazygit()

		t.Shell().UpdateFile("file", "edited by hand\n")

		t.Views().Files().
			IsFocused().
			Lines(
				Contains("file").IsSelected(),
			).
			Press(keys.Universal.Remove)

		t.ExpectPopup().Menu().
			Title(Equals("Resolve file")).
			Select(Contains("Use the version of current-change-branch")).
			Confirm()

		t.ExpectPopup().Confirmation().
			Title(Equals("Resolve file")).
			Content(Contains("Use the version of current-change-branch for file?")).
			Content(Contains("The file has been edited since the conflict.")).
			Content(Contains("Those edits will be lost.")).
			Cancel()

		t.Views().Files().
			Lines(
				Contains("UU file"),
			)

		t.FileSystem().FileContent("file", Equals("edited by hand\n"))
	},
})

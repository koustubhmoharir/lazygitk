package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RenameSimilarityThresholdChange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Change the rename similarity threshold while in the commits panel",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("original", "one\ntwo\nthree\nfour\nfive\n")
		shell.Commit("add original")

		shell.DeleteFileAndAdd("original")
		shell.CreateFileAndAdd("renamed", "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n")
		shell.Commit("change name and contents")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus()

		t.Views().Main().
			Content(Contains("2 files changed +10 -5"))

		t.Views().Commits().
			Press(keys.Universal.DecreaseRenameSimilarityThreshold).
			Tap(func() {
				t.ExpectToast(Equals("Files that are at least 45% similar are shown as renamed"))
			})

		t.Views().Main().
			Content(Contains("R original → renamed")).
			Content(Contains("1 file changed +5 -0"))

		t.Views().Commits().
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			Press(keys.Universal.IncreaseRenameSimilarityThreshold).
			Tap(func() {
				t.ExpectToast(Equals("Files that are at least 50% similar are shown as renamed"))
			}).
			Content(Contains("2 files changed +10 -5"))
	},
})

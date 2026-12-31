package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DropSeveralFullPrompt = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Dropping two selected commits at the top asks how many, and nothing is rebased",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(3)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("commit-03")).
			Press(keys.Universal.RangeSelectDown)
		t.Views().Commits().Press(keys.Universal.Remove)
		t.ExpectPopup().Confirmation().
			Title(Equals("Drop commits")).
			Content(Equals("Drop 2 commits?")).
			Cancel()

		t.Views().Commits().
			Lines(
				Contains("commit-03").IsSelected(),
				Contains("commit-02").IsSelected(),
				Contains("commit-01"),
			)
	},
})

package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectCommitsOfCurrentBranchWithOtherBranchesListed = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Select commits of the current branch lists exactly the checked-out branch's own commits, with other branches listed above and below",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.OtherBranchesListedConfig,
	SetupRepo:    shared.OtherBranchesListedSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("n1").IsSelected(),
				Contains("f3"),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			).
			Press(keys.Commits.SelectCommitsOfCurrentBranch).
			Lines(
				Contains("n1"),
				Contains("f3").IsSelected(),
				Contains("f2").IsSelected(),
				Contains("f1").IsSelected(),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			).
			PressEscape().
			Lines(
				Contains("n1"),
				Contains("f3").IsSelected(),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			)
	},
})

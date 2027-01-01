package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var RemovePatchFromOldestCommitWithOtherBranchesListed = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Removing a custom patch from the checked-out branch's oldest commit keeps its base and leaves other branches where they are, when those are listed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	GitVersion:   AtLeast("2.38.0"),
	SetupConfig: func(cfg *config.AppConfig) {
		shared.OtherBranchesListedConfig(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: shared.OtherBranchesListedSetup,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		otherHead := t.Git().GetCommitHash("other")
		newerHead := t.Git().GetCommitHash("newer")

		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("f1")).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("f1.txt")).
			Press(keys.Universal.FocusMainView)

		// The whole line of f1.txt goes into a custom patch, which is then removed from f1.
		t.Views().Main().
			IsFocused().
			SelectedLines(Contains("+ f1 content")).
			PressTogglePatchLines()

		t.Views().Information().Content(Contains("Building patch"))
		t.Views().Secondary().Content(Contains("+f1 content"))
		t.Common().SelectPatchOption(Contains("Remove patch from original commit"))

		t.Views().Files().IsEmpty()
		t.Views().Commits().
			Lines(
				Contains("f3"),
				Contains("f2"),
				Contains("f1"),
				Contains("n1"),
				Contains("f2"),
				Contains("f1"),
				Contains("o2"),
				Contains("o1"),
				Contains("base"),
			)
		t.Git().SameCommitAs("feature~3", "master")
		t.Git().SameCommitAs("other", otherHead)
		t.Git().SameCommitAs("newer", newerHead)
	},
})

package interactive_rebase

import (
	"fmt"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/presentation"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
	"github.com/jesseduffield/lazygit/pkg/utils/promptmark"
)

var DropMergeCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Drops a merge commit outside of an interactive rebase",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shared.CreateMergeCommit(shell)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		mergeLabel := promptmark.Strip(presentation.CommitLabel(t.Git().GetCommitHash("HEAD"), "Merge branch 'second-change-branch' into first-change-branch"))
		tipLabel := promptmark.Strip(presentation.CommitLabel(t.Git().GetCommitHash("HEAD^2"), "second-change-branch unrelated change"))
		t.Views().Commits().
			Focus().
			Lines(
				Contains("CI ◎─╮ Merge branch 'second-change-branch' into first-change-branch").IsSelected(),
				Contains("CI │ ○ * second-change-branch unrelated change"),
				Contains("CI │ ○ second change"),
				Contains("CI ○ │ first change"),
				Contains("CI ○─╯ * original"),
				Contains("CI ○ three"),
				Contains("CI ○ two"),
				Contains("CI ○ one"),
			).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Drop merge commit")).
					Content(Equals(fmt.Sprintf(
						"Drop the merge %s?\n\nThe 2 commits it merged, up to %s, will also leave this branch.",
						mergeLabel, tipLabel))).
					Confirm()
			}).
			Lines(
				Contains("CI ○ first change").IsSelected(),
				Contains("CI ○ * original"),
				Contains("CI ○ three"),
				Contains("CI ○ two"),
				Contains("CI ○ one"),
			)
	},
})

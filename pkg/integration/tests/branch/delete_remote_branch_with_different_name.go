package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

var DeleteRemoteBranchWithDifferentName = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Delete a remote branch that has a different name than the local branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("one")
		shell.CloneIntoRemote("origin")
		shell.NewBranch("mybranch-local")
		shell.PushBranchAndSetUpstream("origin", "mybranch-local:mybranch-remote")
		shell.Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		sourceOID := t.Git().GetCommitHash("refs/remotes/origin/mybranch-remote")
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("mybranch-local ✓"),
			).
			SelectNextItem().
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().
					Menu().
					Title(Equals("Delete mybranch-local?")).
					Select(MatchesRegexp(`^[[:space:]]*r → Delete remote branch origin/mybranch-remote`)).
					Confirm()
			}).
			Tap(func() {
				t.ExpectPopup().
					Confirmation().
					Title(Equals("Delete remote branch")).
					Content(Contains("Delete mybranch-remote on origin?").Contains(utils.ShortHash(sourceOID)).Contains("This will be rejected if mybranch-remote on origin is no longer at")).
					Confirm()
			}).
			EventuallyContent(Contains("mybranch-local (upstream gone)")).Lines(
			Contains("master"),
			Contains("mybranch-local (upstream gone)").IsSelected(),
		)
	},
})

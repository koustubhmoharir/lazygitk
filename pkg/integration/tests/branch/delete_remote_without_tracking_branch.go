package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DeleteRemoteWithoutTrackingBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Remote deletion is crossed out for a branch that tracks no remote branch, and typing a remote branch is not offered",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CloneIntoRemote("origin").
			EmptyCommit("blah").
			NewBranch("local-only").
			EmptyCommit("on local-only 01").
			Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("master").IsSelected(),
				Contains("local-only"),
			).
			NavigateToLine(Contains("local-only")).
			Press(keys.Universal.Remove).
			Tap(func() {
				// The remote entries are crossed out with the reason, and the menu offers no way
				// to type a remote branch instead.
				menu := t.Common().ReviewBranchDeleteMenu("Delete local-only?")
				menu.Select(MatchesRegexp(`^[[:space:]]*r → Delete remote branch`)).
					Tooltip(Contains("local-only doesn't track a remote branch. To delete one, select it in Remotes."))
				menu.Select(MatchesRegexp(`^[[:space:]]*b → Delete local and remote branch`)).
					Tooltip(Contains("local-only doesn't track a remote branch. To delete one, select it in Remotes."))
				menu.Select(MatchesRegexp(`^[[:space:]]*r → Delete remote branch`)).Confirm()
				t.ExpectToast(Contains("local-only doesn't track a remote branch."))
				t.Views().Confirmation().IsInvisible()
				menu.Cancel()
			}).
			Lines(
				Contains("master"),
				Contains("local-only").IsSelected(),
			)
	},
})

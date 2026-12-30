package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

var DeleteRemoteBranchThatMoved = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A remote branch that moved on the server after review is not deleted, and the server branch is kept",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CloneIntoRemote("origin").
			EmptyCommit("blah").
			NewBranch("moving").
			EmptyCommit("on moving 01").
			PushBranchAndSetUpstream("origin", "moving").
			Checkout("master")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		reviewedOID := t.Git().GetCommitHash("refs/remotes/origin/moving")

		// Another clone moves the server branch after the remote tracking ref was read.
		t.Shell().RunShellCommand(`git clone -q ../origin ../other-clone && git -C ../other-clone checkout -q origin/moving && git -C ../other-clone -c user.name=test -c user.email=test@example.com commit -q --allow-empty -m "moved on server" && git -C ../other-clone push -q origin HEAD:refs/heads/moving`)

		t.Views().Branches().
			Focus().
			NavigateToLine(Contains("moving")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.Common().ReviewBranchDeleteMenu("Delete moving?").
					Select(MatchesRegexp(`^[[:space:]]*r → Delete remote branch origin/moving`)).
					Confirm()
				t.ExpectPopup().
					Confirmation().
					Title(Equals("Delete remote branch")).
					Content(Contains("Delete moving on origin?").Contains(utils.ShortHash(reviewedOID))).
					Confirm()
				t.ExpectPopup().
					Alert().
					Title(Equals("Error")).
					Content(Contains("moving was not deleted on origin, because it is no longer at").Contains("Fetch, then review it again.")).
					Confirm()
			}).
			Lines(
				Contains("master"),
				Contains("moving").IsSelected(),
			)

		t.Common().AssertRefOID("refs/remotes/origin/moving", reviewedOID)
		t.Shell().RunShellCommand("test \"$(git --git-dir=../origin rev-parse refs/heads/moving)\" != \"" + reviewedOID + "\"")
	},
})

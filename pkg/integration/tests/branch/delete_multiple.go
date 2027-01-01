package branch

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/utils"
)

var DeleteMultiple = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Try some combinations of local and remote branch deletions with a range selection of branches",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
		config.GetUserConfig().Git.RemoteBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		shell.
			CloneIntoRemote("origin").
			CloneIntoRemote("other-remote").
			EmptyCommit("blah").
			NewBranch("branch-01").
			EmptyCommit("on branch-01 01").
			PushBranchAndSetUpstream("origin", "branch-01").
			EmptyCommit("on branch-01 02").
			NewBranch("branch-02").
			EmptyCommit("on branch-02 01").
			PushBranchAndSetUpstream("origin", "branch-02").
			NewBranchFrom("branch-03", "master").
			EmptyCommit("on branch-03 01").
			NewBranch("current-head").
			EmptyCommit("on current-head").
			NewBranchFrom("branch-04", "master").
			EmptyCommit("on branch-04 01").
			PushBranchAndSetUpstream("other-remote", "branch-04").
			EmptyCommit("on branch-04 02").
			NewBranchFrom("branch-05", "master").
			EmptyCommit("on branch-05 01").
			PushBranchAndSetUpstream("origin", "branch-05").
			NewBranchFrom("branch-06", "master").
			EmptyCommit("on branch-06 01").
			PushBranch("origin", "branch-06").
			PushBranchAndSetUpstream("other-remote", "branch-06").
			EmptyCommit("on branch-06 02").
			Checkout("current-head")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		branch05OID := t.Git().GetCommitHash("refs/remotes/origin/branch-05")
		branch06OID := t.Git().GetCommitHash("refs/remotes/other-remote/branch-06")
		t.Views().Branches().
			Focus().
			Lines(
				Contains("current-head").IsSelected(),
				Contains("branch-01 ↑1"),
				Contains("branch-02 ✓"),
				Contains("branch-03"),
				Contains("branch-04 ↑1"),
				Contains("branch-05 ✓"),
				Contains("branch-06 ↑1"),
				Contains("master"),
			).
			Press(keys.Universal.RangeSelectDown).

			// A selected range containing the checked-out branch cannot delete local refs.
			Press(keys.Universal.Remove).
			Tap(func() {
				t.Common().ReviewBranchDeleteMenu("Delete 2 branches?").Cancel()
			}).
			// Fork: a range joins the selection on the next plain move, so Escape drops it first.
			PressEscape().

			// Delete branch-03 and branch-04. branch-04 has one commit that no other branch
			// reaches, so the confirmation counts it.
			NavigateToLine(Contains("branch-03")).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.Common().ReviewBranchDeleteMenu("Delete 2 branches?").
					Select(MatchesRegexp(`^[[:space:]]*c → Delete local branches`)).
					Confirm()
				t.ExpectPopup().
					Confirmation().
					Title(Equals("Delete local branches")).
					Content(Contains("Delete 2 branches?").Contains("branch-03").Contains("branch-04").Contains("1 commit would become unreachable from any branch.")).
					Confirm()
			}).
			EventuallyContent(Contains("branch-05 ✓").DoesNotContain("branch-03").DoesNotContain("branch-04")).Lines(
			Contains("current-head"),
			Contains("branch-01 ↑1"),
			Contains("branch-02 ✓"),
			Contains("branch-05 ✓").IsSelected(),
			Contains("branch-06 ↑1"),
			Contains("master"),
		).

			// Delete remote branches of branch-05 and branch-06. They are on different remotes,
			// and each confirmation line names the commit the server branch must still be at.
			NavigateToLine(Contains("branch-05")).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.Common().ReviewBranchDeleteMenu("Delete 2 branches?").
					Select(MatchesRegexp(`^[[:space:]]*r → Delete remote branches`)).
					Confirm()
			}).
			Tap(func() {
				t.ExpectPopup().
					Confirmation().
					Title(Equals("Delete remote branches")).
					Content(Contains("Delete 2 remote branches?").
						Contains("branch-05 on origin (" + utils.ShortHash(branch05OID) + ")").
						Contains("branch-06 on other-remote (" + utils.ShortHash(branch06OID) + ")").
						Contains("Each deletion will be rejected if the branch on the remote is no longer at the commit shown.")).
					Confirm()
			}).
			Tap(func() {
				checkRemoteBranches(t, keys, "origin", []string{
					"branch-01",
					"branch-02",
					"branch-06",
				})
				checkRemoteBranches(t, keys, "other-remote", []string{
					"branch-04",
				})
			}).
			EventuallyContent(Contains("branch-05 (upstream gone)")).Lines(
			Contains("current-head"),
			Contains("branch-01 ↑1"),
			Contains("branch-02 ✓"),
			Contains("branch-05 (upstream gone)").IsSelected(),
			Contains("branch-06 (upstream gone)").IsSelected(),
			Contains("master"),
		).

			// The range is still selected, as its local branches still exist.
			PressEscape().

			// Delete both local and remote branches of branch-01 and branch-02. branch-01 has one
			// commit that no other branch reaches, so the confirmation counts it.
			NavigateToLine(Contains("branch-01")).
			Press(keys.Universal.RangeSelectDown).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.Common().ReviewBranchDeleteMenu("Delete 2 branches?").
					Select(MatchesRegexp(`^[[:space:]]*b → Delete local and remote branches`)).
					Confirm()
				t.ExpectPopup().
					Confirmation().
					Title(Equals("Delete local and remote branches")).
					Content(Contains("Delete 2 branches and their remote branches?").
						Contains("branch-01, and branch-01 on origin (").
						Contains("branch-02, and branch-02 on origin (").
						Contains("3 commits would become unreachable from any branch.")).
					Confirm()
			}).
			EventuallyContent(Contains("branch-05 (upstream gone)")).Lines(
			Contains("current-head"),
			Contains("branch-05 (upstream gone)").IsSelected(),
			Contains("branch-06 (upstream gone)"),
			Contains("master"),
		).
			Tap(func() {
				checkRemoteBranches(t, keys, "origin", []string{
					"branch-06",
				})
				checkRemoteBranches(t, keys, "other-remote", []string{
					"branch-04",
				})
			})
	},
})

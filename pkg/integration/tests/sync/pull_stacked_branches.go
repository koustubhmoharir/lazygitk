package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PullStackedBranches = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Review a rewritten checked-out branch and refuse its rewritten lower branch without moving local refs",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Git.LocalBranchSortOrder = "alphabetical"
	},
	SetupRepo: func(shell *Shell) {
		createStackRewrittenOnTheRemote(shell)
		shell.Checkout("branch3")
		shell.SetConfig("pull.rebase", "true")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		branch1OID := t.Git().GetCommitHash("refs/heads/branch1")
		branch2OID := t.Git().GetCommitHash("refs/heads/branch2")
		branch3OID := t.Git().GetCommitHash("refs/heads/branch3")
		masterOID := t.Git().GetCommitHash("refs/heads/master")
		target3OID := t.Git().GetCommitHash("refs/remotes/origin/branch3")

		t.Views().Files().IsFocused().Press(keys.Universal.Pull)
		t.ExpectPopup().Menu().Title(MatchesRegexp("^Pull .+ from where\\?$")).
			Select(Contains("Pull this branch and the branches stacked below it…")).Confirm()
		t.ExpectPopup().Menu().Title(MatchesRegexp("^Pull .+ from where\\?$")).
			Select(Contains("Fetch and continue")).Confirm()
		t.ConfirmFastForwardFetch("branch3", "origin", "branch3")
		t.ExpectPopup().Menu().Title(MatchesRegexp("^How should .+ be updated\\?$")).
			Select(Contains("As Git is configured")).Confirm()
		t.ExpectPopup().Confirmation().Title(Equals("Update")).
			Content(Contains(target3OID[:8])).Confirm()

		t.ExpectPopup().Menu().Title(MatchesRegexp("^Pull .+ from where\\?$")).
			Select(Contains("Fetch and continue")).Confirm()
		t.ConfirmFastForwardFetch("branch2", "origin", "branch2")
		diverged := t.ExpectPopup().Menu().Title(MatchesRegexp("^.+ can't be fast-forwarded$"))
		t.Views().Menu().Content(Contains("It has diverged from origin/branch2"))
		t.Views().Menu().Content(Contains("Cancel"))
		diverged.Cancel()

		if t.Git().GetCommitHash("refs/heads/branch1") != branch1OID ||
			t.Git().GetCommitHash("refs/heads/branch2") != branch2OID ||
			t.Git().GetCommitHash("refs/heads/branch3") != branch3OID ||
			t.Git().GetCommitHash("refs/heads/master") != masterOID {
			t.Fail("Reviewing the rewritten stack moved a local branch")
		}
	},
})

package sync

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PushSelectedBranchChooseRemote = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Push a selected branch with no configured remote by choosing the remote from the menu, then pushing from the push menu",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("tracked", "base\n").Commit("base")
		shell.CloneIntoRemote("origin")
		shell.NewBranch("topic").EmptyCommit("topic-tip")
		shell.Checkout("master").EmptyCommit("master-tip")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		headOID := t.Git().GetCommitHash("HEAD")
		topicOID := t.Git().GetCommitHash("refs/heads/topic")
		remoteMasterOID := t.Git().GetCommitHash("refs/remotes/origin/master")

		t.Views().Branches().Focus().NavigateToLine(Contains("topic")).Press(keys.Universal.Push)
		t.ExpectPopup().Menu().
			Title(Equals("Push selected branch")).
			Select(MatchesRegexp("Choose remote")).
			Confirm()
		t.ExpectPopup().Menu().Title(Equals("Choose remote…")).Select(Contains("origin")).Confirm()

		// Choosing the remote returns to the push menu, which shows it for review.
		t.ExpectPopup().Menu().Title(Equals("Push selected branch")).
			Content(Contains("Remote: origin"))
		t.Shell().RunShellCommand("! git --git-dir=../origin show-ref --verify --quiet refs/heads/topic")
		t.ExpectPopup().Menu().Title(Equals("Push selected branch")).
			Select(Contains("Push this branch")).Confirm()

		// The assertions below wait for the push to finish.
		t.Shell().RunShellCommand("git --git-dir=../origin rev-parse --verify refs/heads/topic > .git/assert-push-chosen-remote-topic")
		t.FileSystem().FileContent(".git/assert-push-chosen-remote-topic", Equals(topicOID+"\n"))
		t.Shell().RunShellCommand("git --git-dir=../origin rev-parse --verify refs/heads/master > .git/assert-push-chosen-remote-master")
		t.FileSystem().FileContent(".git/assert-push-chosen-remote-master", Equals(remoteMasterOID+"\n"))
		t.Git().CurrentBranchName("master")
		if got := t.Git().GetCommitHash("HEAD"); got != headOID {
			t.Fail("Pushing the selected branch with a chosen remote changed HEAD")
		}
	},
})

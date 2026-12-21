package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkUpdateRebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Update offers an explicit rebase after fetching diverged history",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(s *Shell) {
		s.EmptyCommit("base").CloneIntoRemote("origin").SetBranchUpstream("master", "origin/master").CreateFileAndAdd("file", "local").Commit("local change")
		s.RunShellCommand(`git push ../origin "$(git commit-tree HEAD~1^{tree} -p HEAD~1 -m incoming)":refs/heads/master`)
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		commits := t.Views().Commits().Focus()
		before := t.Git().GetCommitHash("HEAD")
		commits.Press(config.Keybinding{"u"})
		t.Views().Menu().IsFocused().Content(Contains("incoming").Contains("Rebase").Contains("Merge")).Press(config.Keybinding{"r"})
		commits.EventuallyContent(Contains("incoming"))
		if t.Git().GetCommitHash("HEAD") == before || t.Git().GetCommitHash("HEAD^1") != t.Git().GetCommitHash("origin/master") {
			t.Fail("local commit was not rebased onto fetched tip")
		}
	},
})

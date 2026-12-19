package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Rebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Begins an interactive rebase, then moves, drops, and edits some commits",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.EmptyCommit("first commit to edit")
		shell.EmptyCommit("commit to squash")
		shell.EmptyCommit("second commit to edit")
		shell.EmptyCommit("commit to drop")

		shell.CreateFileAndAdd("fixup-commit-file", "fixup-commit-file")
		shell.Commit("commit to fixup")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("commit to fixup"),
				Contains("commit to drop"),
				Contains("second commit to edit"),
				Contains("commit to squash"),
				Contains("first commit to edit"),
				Contains("initial commit"),
			).
			NavigateToLine(Contains("first commit to edit")).
			Tap(func() {
				t.Common().StartInteractiveRebaseFromSelection()
			}).
			Lines(
				Contains("─── Pending rebase todos"),
				MatchesRegexp("pick.*commit to fixup"),
				MatchesRegexp("pick.*commit to drop"),
				MatchesRegexp("pick.*second commit to edit"),
				MatchesRegexp("pick.*commit to squash"),
				Contains("─── Commits"),
				Contains("first commit to edit").IsSelected(),
				Contains("initial commit"),
			).
			// Move the commit to squash up, so it is picked before the second commit to edit
			SelectPreviousItem().
			Press(keys.Commits.MoveUpCommit).
			Lines(
				Contains("─── Pending rebase todos"),
				MatchesRegexp("pick.*commit to fixup"),
				MatchesRegexp("pick.*commit to drop"),
				MatchesRegexp("pick.*commit to squash").IsSelected(),
				MatchesRegexp("pick.*second commit to edit"),
				Contains("─── Commits"),
				Contains("first commit to edit"),
				Contains("initial commit"),
			).
			SelectPreviousItem().
			Press(keys.Universal.Remove).
			Lines(
				Contains("─── Pending rebase todos"),
				MatchesRegexp("pick.*commit to fixup"),
				MatchesRegexp("drop.*commit to drop").IsSelected(),
				MatchesRegexp("pick.*commit to squash"),
				MatchesRegexp("pick.*second commit to edit"),
				Contains("─── Commits"),
				Contains("first commit to edit"),
				Contains("initial commit"),
			).
			SelectNextItem().
			SelectNextItem().
			Press(keys.Universal.Edit).
			Lines(
				Contains("─── Pending rebase todos"),
				MatchesRegexp("pick.*commit to fixup"),
				MatchesRegexp("drop.*commit to drop"),
				MatchesRegexp("pick.*commit to squash"),
				MatchesRegexp("edit.*second commit to edit").IsSelected(),
				Contains("─── Commits"),
				Contains("first commit to edit"),
				Contains("initial commit"),
			).
			Tap(func() {
				t.Common().ContinueRebase()
			}).
			Lines(
				Contains("─── Pending rebase todos"),
				MatchesRegexp("pick.*commit to fixup"),
				MatchesRegexp("drop.*commit to drop"),
				MatchesRegexp("pick.*commit to squash"),
				Contains("─── Commits"),
				Contains("second commit to edit").IsSelected(),
				Contains("first commit to edit"),
				Contains("initial commit"),
			).
			Tap(func() {
				t.Common().ContinueRebase()
			}).
			Lines(
				Contains("commit to fixup"),
				Contains("commit to squash"),
				Contains("second commit to edit"),
				Contains("first commit to edit"),
				Contains("initial commit"),
			).
			NavigateToLine(Contains("commit to fixup")).
			Tap(func() {
				// The fixup commit was picked as its own commit, so its file is still in it
				t.Views().Main().Content(
					Contains("fixup-commit-file"),
				)
			})
	},
})

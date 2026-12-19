package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var EditAndMoveNeedARebase = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Outside a rebase, edit, move and drag in Commits say to start one with g i; inside one, they edit the todo list",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("main")
		shell.EmptyCommit("initial commit")
		shell.EmptyCommit("last main commit")

		shell.NewBranch("feature-branch")
		shell.EmptyCommit("feature one")
		shell.EmptyCommit("feature two")
		shell.EmptyCommit("feature three")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("feature two")).
			Lines(
				Contains("feature three"),
				Contains("feature two").IsSelected(),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			Press(keys.Commits.MoveDownCommit).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: Start an interactive rebase first (i)"))
			}).
			Lines(
				Contains("feature three"),
				Contains("feature two").IsSelected(),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			Press(keys.Commits.MoveUpCommit).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: Start an interactive rebase first (i)"))
			}).
			Lines(
				Contains("feature three"),
				Contains("feature two").IsSelected(),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			Press(keys.Universal.Edit).
			Tap(func() {
				t.ExpectToast(Equals("Disabled: Start an interactive rebase first (i)"))
			}).
			Lines(
				Contains("feature three"),
				Contains("feature two").IsSelected(),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			)

		// A click and hold on the selected commit, dragged up, starts no move: no drop
		// indicator is drawn, and the order is the same after the release.
		t.Views().Commits().
			ClickAndHold(1, 1).
			MouseMove(1, 0).
			TopLines(
				Contains("feature three"),
				Contains("feature two"),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			MouseRelease().
			Lines(
				Contains("feature three"),
				Contains("feature two"),
				Contains("feature one"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			// The drag left a range selection behind; Escape clears it.
			PressEscape()

		t.Views().Commits().
			NavigateToLine(Contains("feature three"))

		t.Common().StartInteractiveRebaseForBranch()

		t.Views().Commits().
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("feature three").IsSelected(),
				Contains("feature two"),
				Contains("feature one"),
				Contains("─── Commits"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			// Moving a todo down, and editing one, both act on the paused rebase.
			Press(keys.Commits.MoveDownCommit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("feature two"),
				Contains("feature three").IsSelected(),
				Contains("feature one"),
				Contains("─── Commits"),
				Contains("last main commit"),
				Contains("initial commit"),
			).
			NavigateToLine(Contains("feature one")).
			Press(keys.Universal.Edit).
			Lines(
				Contains("─── Pending rebase todos"),
				Contains("feature two"),
				Contains("feature three"),
				Contains("edit").Contains("feature one").IsSelected(),
				Contains("─── Commits"),
				Contains("last main commit"),
				Contains("initial commit"),
			)

		t.Common().AbortRebase()
	},
})

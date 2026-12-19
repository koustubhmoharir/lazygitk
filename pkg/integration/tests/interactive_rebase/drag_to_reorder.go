package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DragToReorder = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Drag a selected todo range multiple rows in one operation in an interactive rebase",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateNCommits(5)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("commit-01")).
			Tap(func() {
				t.Common().StartInteractiveRebaseFromSelection()
			}).
			NavigateToLine(Contains("commit-05")).
			Press(keys.Universal.RangeSelectDown).
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
				Contains("commit-03"),
				Contains("commit-02"),
			).
			ClickAndHold(1, 2).
			MouseMove(1, 4).
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("drop here"),
				Contains("─── Commits"),
			).
			PressEscape().
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("─── Commits"),
			).
			MouseMove(1, 5).
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("─── Commits"),
			).
			MouseRelease().
			ClickAndHold(1, 2).
			MouseMove(1, 4).
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("drop here"),
				Contains("─── Commits"),
			).
			SelectNextItem().
			SelectedLines(
				Contains("commit-03"),
			).
			MouseRelease().
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
				Contains("─── Commits"),
			).
			ClickAndHold(1, 3).
			MouseMove(1, 1).
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("drop here"),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
			).
			MouseRelease().
			TopLines(
				Contains("─── Pending rebase todos"),
				Contains("commit-05").IsSelected(),
				Contains("commit-04").IsSelected(),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("─── Commits"),
			).
			ClickAndHold(1, 2).
			MouseRelease().
			SelectedLines(
				Contains("commit-04"),
			).
			// The drags left the todo order as it was, so continuing the rebase keeps it.
			Tap(func() {
				t.Common().ContinueRebase()
			}).
			Lines(
				Contains("commit-05"),
				Contains("commit-04"),
				Contains("commit-03"),
				Contains("commit-02"),
				Contains("commit-01"),
			)
	},
})

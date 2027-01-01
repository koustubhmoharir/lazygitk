package tag

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DeleteUnreachable = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Delete tags, and see the commits that would become unreachable, also for a tag hidden by a filter",
	Skip:        false,
	SetupConfig: func(appConfig *config.AppConfig) {
		shared.UseDefaultKeymap(appConfig)
	},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		// The tags are sorted by date, newest first.
		shell.EmptyCommitWithDate("on master", "2024-01-03 10:00:00")
		shell.CreateLightweightTag("on-master", "HEAD")
		shell.NewBranch("side")
		shell.EmptyCommitWithDate("only on side", "2024-01-02 10:00:00")
		shell.CreateLightweightTag("only-tag", "HEAD")
		shell.Checkout("master")
		shell.RunCommand([]string{"git", "branch", "-D", "side"})
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Tags().
			Focus().
			Lines(
				Contains("on-master").IsSelected(),
				Contains("only-tag"),
			).
			NavigateToLine(Contains("only-tag")).
			Press(config.Keybinding{"<delete>"}).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Delete only-tag?")).
					Content(Contains("Deleting it here would make 1 commit unreachable from any branch or tag.")).
					Cancel()
			}).
			NavigateToLine(Contains("on-master")).
			Press(config.Keybinding{"<delete>"}).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Delete on-master?")).
					Content(DoesNotContain("unreachable")).
					Cancel()
			}).
			// Space puts both tags in the set; the filter then hides on-master, which stays in it.
			Press(config.Keybinding{"<space>"}).
			Press(config.Keybinding{"j"}).
			Press(config.Keybinding{"<space>"}).
			ExplicitSelection(Contains("on-master"), Contains("only-tag")).
			FilterOrSearch("only").
			Lines(
				Contains("only-tag"),
			).
			Press(config.Keybinding{"<delete>"}).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Delete 2 tags?")).
					Content(Contains("on-master")).
					Content(Contains("only-tag")).
					Content(Contains("Deleting them here would make 1 commit unreachable from any branch or tag.")).
					Cancel()
			})
	},
})

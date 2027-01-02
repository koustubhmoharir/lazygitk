package bisect

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var Skip = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Start a git bisect and skip a few commits (selected or current)",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(10)
	},
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Git.Log.ShowGraph = "never"
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("commit-10")).
			Press(keys.Commits.ViewBisectOptions).
			Tap(func() {
				t.ExpectPopup().Menu().Title(Equals("Bisect")).Select(MatchesRegexp(`(Mark|Start with) .* as bad`)).Confirm()
			}).
			NavigateToLine(Contains("commit-01")).
			Press(keys.Commits.ViewBisectOptions).
			Tap(func() {
				t.ExpectPopup().Menu().Title(Equals("Bisect")).Select(MatchesRegexp(`(Mark|Start with) .* as good`)).Confirm()
				t.Views().Information().Content(Contains("Bisecting"))
			}).
			Lines(
				Contains("CI commit-10").Contains("<-- bad"),
				Contains("CI commit-09").DoesNotContain("<--"),
				Contains("CI commit-08").DoesNotContain("<--"),
				Contains("CI commit-07").DoesNotContain("<--"),
				Contains("CI commit-06").DoesNotContain("<--"),
				Contains("CI commit-05").Contains("<-- current").IsSelected(),
				Contains("CI commit-04").DoesNotContain("<--"),
				Contains("CI commit-03").DoesNotContain("<--"),
				Contains("CI commit-02").DoesNotContain("<--"),
				Contains("CI commit-01").Contains("<-- good"),
			).
			Press(keys.Commits.ViewBisectOptions).
			Tap(func() {
				t.ExpectPopup().Menu().Title(Equals("Bisect")).
					// Does not show a "Skip … which is selected" entry:
					Lines(
						Contains("b → Mark ").Contains("as bad"),
						Contains("g → Mark ").Contains("as good"),
						Contains("s → Skip ").Contains("which is checked out"),
						Contains("r → End the bisect"),
						Contains("Cancel"),
					).
					Select(Contains("which is checked out")).Confirm()
			}).
			// Skipping the current commit selects the new current commit:
			Lines(
				Contains("CI commit-10").Contains("<-- bad"),
				Contains("CI commit-09").DoesNotContain("<--"),
				Contains("CI commit-08").DoesNotContain("<--"),
				Contains("CI commit-07").DoesNotContain("<--"),
				Contains("CI commit-06").Contains("<-- current").IsSelected(),
				Contains("CI commit-05").Contains("<-- skipped"),
				Contains("CI commit-04").DoesNotContain("<--"),
				Contains("CI commit-03").DoesNotContain("<--"),
				Contains("CI commit-02").DoesNotContain("<--"),
				Contains("CI commit-01").Contains("<-- good"),
			).
			NavigateToLine(Contains("commit-07")).
			Press(keys.Commits.ViewBisectOptions).
			Tap(func() {
				t.ExpectPopup().Menu().Title(Equals("Bisect")).
					// Does show a "Skip … which is selected" entry:
					Lines(
						Contains("b → Mark ").Contains("as bad"),
						Contains("g → Mark ").Contains("as good"),
						Contains("s → Skip ").Contains("which is checked out"),
						Contains("S → Skip ").Contains("which is selected"),
						Contains("r → End the bisect"),
						Contains("Cancel"),
					).
					Select(Contains("which is selected")).Confirm()
			}).
			// Skipping a selected, non-current commit keeps the selection
			// there:
			SelectedLine(Contains("CI commit-07").Contains("<-- skipped"))
	},
})

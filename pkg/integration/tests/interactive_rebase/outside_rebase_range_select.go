package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var OutsideRebaseRangeSelect = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Do various things with range selection in the commits view when outside rebase",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.
			CreateNCommits(10)
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			TopLines(
				Contains("commit-10").IsSelected(),
			).
			Press(keys.Universal.RangeSelectDown).
			TopLines(
				Contains("commit-10").IsSelected(),
				Contains("commit-09").IsSelected(),
				Contains("commit-08"),
			).
			// Drop commits
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Drop commit")).
					Content(Contains("Are you sure you want to drop the selected commit(s)?")).
					Confirm()
			}).
			TopLines(
				Contains("commit-08").IsSelected(),
				Contains("commit-07"),
			).
			Press(keys.Universal.RangeSelectDown).
			TopLines(
				Contains("commit-08").IsSelected(),
				Contains("commit-07").IsSelected(),
				Contains("commit-06"),
			).
			// Drop the range that is still selected
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Drop commit")).
					Content(Contains("Are you sure you want to drop the selected commit(s)?")).
					Confirm()
			}).
			TopLines(
				Contains("commit-06").IsSelected(),
				Contains("commit-05"),
				Contains("commit-04"),
			).
			Press(keys.Universal.RangeSelectDown).
			TopLines(
				Contains("commit-06").IsSelected(),
				Contains("commit-05").IsSelected(),
				Contains("commit-04"),
			)
	},
})

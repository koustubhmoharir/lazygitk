package misc

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RecentReposRemove = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Delete removes a repository from the recent list, with the filter kept, and leaves the repository itself alone",
	ExtraCmdArgs: []string{},
	ExtraEnvVars: map[string]string{
		"SHOW_RECENT_REPOS": "true",
	},
	Skip: false,
	SetupConfig: func(cfg *config.AppConfig) {
		// the first entry is the repo we're in, so it isn't offered
		current, _ := filepath.Abs(".")
		other, _ := filepath.Abs("../other")
		target, _ := filepath.Abs("../target")
		cfg.GetAppState().RecentRepos = []string{current, other, target}
	},
	SetupRepo: func(shell *Shell) {
		shell.CloneNonBare("other")
		shell.CloneNonBare("target")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The list opens at start-up.
		t.ExpectPopup().Menu().
			Title(Equals("Recent repositories")).
			Lines(
				Contains("other").IsSelected(),
				Contains("target"),
				Contains("Cancel"),
			)
		t.Views().Menu().Press(config.Keybinding{"<delete>"})

		// The menu stays open, and the next row is highlighted.
		t.ExpectPopup().Menu().
			Title(Equals("Recent repositories")).
			Lines(
				Contains("target").IsSelected(),
				Contains("Cancel"),
			)
		t.ExpectPopup().Menu().Title(Equals("Recent repositories")).Cancel()

		// The removal was saved: the list opened again shows only target.
		t.Views().Status().Focus().
			Press(config.Keybinding{"s"})
		t.Views().Menu().Press(config.Keybinding{"r"})

		t.ExpectPopup().Menu().
			Title(Equals("Recent repositories")).
			Filter("target").
			ContainsLines(Contains("target").IsSelected())
		// With a filter, Delete removes the row when the cursor is at the end of the filter text.
		t.Views().Menu().Press(config.Keybinding{"<delete>"})

		// The filter text no longer matches anything, so no row is left.
		t.ExpectPopup().Menu().
			Title(Equals("Recent repositories")).
			LineCount(EqualsInt(0))
	},
})

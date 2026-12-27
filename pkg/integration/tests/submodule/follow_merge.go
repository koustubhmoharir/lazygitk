package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowMerge = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A merge that stops on a conflict does not update the submodules",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		// Both branches add the same file, so the merge conflicts.
		setupTopicUpdatingSubmodule(shell, "conflicted", "conflicted")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		expectSubmodule(t, "v1\n", true)

		t.Views().Branches().Focus().
			NavigateToLine(Contains("topic")).
			Press(config.Keybinding{"m"})
		t.ExpectPopup().Menu().Title(Equals("Merge")).
			Select(MatchesRegexp(`^[[:space:]]*m → Merge using configured options`)).Confirm()
		t.ExpectPopup().Menu().Title(Equals("Conflicts!")).
			Select(Contains("View conflicts")).Confirm()

		// Files lists only the conflicts, so lib's state is read from disk.
		t.Views().Files().IsFocused().
			Lines(Contains("conflicted"))
		expectSubmodule(t, "v1\n", true)
	},
})

package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowMergeInTerminal = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A submodule follows a merge commit, which Git makes in the terminal",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		setupTopicUpdatingSubmodule(shell, "from-master", "from-topic")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		expectSubmodule(t, "v1\n", true)

		t.Views().Branches().Focus().
			NavigateToLine(Contains("topic")).
			Press(config.Keybinding{"m"})
		t.ExpectPopup().Menu().Title(Equals("Merge")).
			Select(MatchesRegexp(`^[[:space:]]*m → Merge using configured options`)).Confirm()

		t.Views().Commits().ContainsLines(Contains(`Merge branch "topic"`))
		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v2\n", true)
	},
})

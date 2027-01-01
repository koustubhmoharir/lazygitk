package remote

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var PruneNothing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Prune with g p when every remote-tracking branch still exists on origin says so, and removes nothing",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("commit")
		shell.CloneIntoRemote("origin")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Remotes().
			Focus().
			Lines(
				Contains("origin").IsSelected(),
			).
			Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"p"})

		t.ExpectToast(Equals("All branches of origin still exist there"))
	},
})

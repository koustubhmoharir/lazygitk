package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowHardReset = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A submodule in sync follows a hard reset",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo:    setupFollowedSubmodule,
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.Views().Commits().Focus().
			NavigateToLine(Contains("add submodule")).
			Press(config.Keybinding{"s"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Hard reset")).
			Content(Contains("Are you sure you want to do a hard reset?")).
			Confirm()

		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v1\n", false)
	},
})

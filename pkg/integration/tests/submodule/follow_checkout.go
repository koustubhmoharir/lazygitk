package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FollowCheckout = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A submodule in sync follows a checkout there and back, and returns to its branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo:    setupFollowedSubmodule,
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		expectSubmodule(t, "v2\n", true)

		switchToBranch(t, "old")
		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v1\n", false)

		switchToBranch(t, "master")
		t.Views().Commits().ContainsLines(Contains("update submodule"))
		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v2\n", true)

		// Undoing the checkout takes the submodule back too.
		t.Views().Branches().Press(config.Keybinding{"z"})
		t.Views().Menu().Press(config.Keybinding{"u"})
		t.ExpectPopup().Confirmation().
			Title(Equals("Undo")).
			Content(Contains("old")).
			Confirm()
		t.Views().Files().IsEmpty()
		expectSubmodule(t, "v1\n", false)
	},
})

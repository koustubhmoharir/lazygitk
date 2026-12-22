package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkLightHintButtons = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Render command hints for a light terminal",
	SetupConfig: func(c *config.AppConfig) {
		shared.UseDefaultKeymap(c)
		c.GetUserConfig().Gui.ColorScheme = "light"
	},
	SetupRepo: func(shell *Shell) { shell.CreateFileAndAdd("old.txt", "a").Commit("first") },
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.Views().Commits().Focus()
		t.Views().Options().ContainsColoredText("#80500b", "v f").ContainsColoredText("#374151", "All files")
	},
})

package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkHintButtons = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Click command hints without changing the selected commit",
	SetupConfig: func(c *config.AppConfig) {
		shared.UseDefaultKeymap(c)
		c.GetUserConfig().Gui.ColorScheme = "dark"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("old.txt", "a").Commit("first").CreateFileAndAdd("new.txt", "b").Commit("second")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		commits := t.Views().Commits().Focus().NavigateToLine(Contains("first"))
		options := t.Views().Options().Content(Contains("Enter, v d Changed files  v f All files  d w Compare Work"))
		options.ContainsColoredText("#e0be7e", "v f").ContainsColoredText("#d8dee9", "All files")
		options.Click(len("Enter, v d Changed files"), 0) // The gap between the first two buttons is inert.
		commits.IsFocused().SelectedLine(Contains("first"))
		options.ClickAndHold(1, 0)
		commits.IsFocused()
		options.MouseMove(32, 0).MouseRelease()
		commits.IsFocused().SelectedLine(Contains("first"))
		// A new selection cannot inherit the press, even on the same button.
		options.ClickAndHold(1, 0)
		commits.SelectPreviousItem().SelectedLine(Contains("second"))
		options.MouseRelease()
		commits.IsFocused().NavigateToLine(Contains("first"))
		t.ClickHint("All files")
		t.Views().CommitFiles().IsFocused().Content(Contains("old.txt"))
		t.GlobalPress(config.Keybinding{"<esc>"})
		commits.IsFocused().SelectedLine(Contains("first"))
		t.ClickHint("F10 Actions")
		t.Views().Menu().IsFocused().Title(Equals("Context menu"))
		t.ClickHint("Close/Cancel")
		commits.IsFocused().SelectedLine(Contains("first"))
		t.ClickHint("…")
		t.Views().Menu().IsFocused().Title(Equals("Context menu"))
		t.GlobalPress(config.Keybinding{"<esc>"})
		commits.IsFocused().SelectedLine(Contains("first"))
	},
})

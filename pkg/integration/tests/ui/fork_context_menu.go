package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkContextMenu = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Discover item actions using hints, F10 and right-click",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("old.txt", "a").Commit("first").CreateFileAndAdd("new.txt", "b").Commit("second")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		press := func(keys ...string) {
			for _, key := range keys {
				t.GlobalPress(config.Keybinding{key})
			}
		}
		commits := t.Views().Commits().Focus()
		t.Views().Options().Content(Contains("v f").Contains("d w"))
		press("<f10>")
		t.Views().Menu().IsFocused().Title(Equals("Context menu")).Content(Contains("Inspect").Contains("External applications").Contains("Compare and review"))
		press("v")
		t.Views().Menu().Title(Equals("v"))
		press("<esc>")
		t.Views().Menu().Title(Equals("Context menu"))
		press("v", "f")
		files := t.Views().CommitFiles().IsFocused().NavigateToLine(Contains("old.txt"))
		t.Views().Options().Content(Contains("v b"))
		press("<f10>", "e")
		t.Views().Menu().Title(Equals("e"))
		press("<esc>", "<esc>")
		files.IsFocused()
		press("<f10>")
		t.Views().Menu().NavigateToLine(Contains("Exit subview")).PressEnter()
		commits.IsFocused()

		// Dismissing either level with an outside click keeps the origin active.
		commits.NavigateToLine(Contains("second"))
		press("<f10>")
		t.Views().Main().Click(85, 1)
		commits.IsFocused().SelectedLine(Contains("second"))
		press("<f10>", "v")
		t.Views().Menu().Title(Equals("v"))
		t.Views().Main().Click(85, 1)
		commits.IsFocused().SelectedLine(Contains("second"))

		// A context menu activates both the group and its child on one click.
		commits.RightClick(4, 0)
		t.Views().Menu().Title(Equals("Context menu")).Click(1, 1) // Inspect
		t.Views().Menu().IsFocused().Title(Equals("v"))
		t.Views().Menu().Click(1, 1) // All files
		files.IsFocused().Content(Contains("old.txt").Contains("new.txt"))
		press("<esc>")
		commits.IsFocused()

		// A keyboard-opened prefix menu retains normal single-click selection.
		press("v")
		t.Views().Menu().IsFocused().Title(Equals("v"))
		t.Views().Menu().Click(1, 1).IsFocused().SelectedLine(Contains("All files"))
		press("<esc>")
		commits.IsFocused()

		t.Views().Files().Focus()
		commits.RightClick(4, 1)
		t.Views().Menu().IsFocused().Title(Equals("Context menu"))
		press("<esc>")
		commits.IsFocused().SelectedLine(Contains("first"))
		press("<space>")
		commits.ExplicitSelection(Contains("first")).RightClick(4, 1)
		t.Views().Menu().IsFocused()
		press("<esc>")
		commits.ExplicitSelection(Contains("first")).RightClick(4, 0)
		t.Views().Menu().IsFocused()
		press("<esc>")
		commits.ExplicitSelection().SelectedLine(Contains("second"))
		commits.NavigateToLine(Contains("first")).Press(config.Keybinding{"<space>"})
		commits.NavigateToLine(Contains("second")).Press(config.Keybinding{"<space>"})
		commits.ExplicitSelection(Contains("second"), Contains("first"))
		press("<f10>")
		t.Views().Menu().NavigateToLine(Contains("Clear selection")).PressEnter()
		commits.IsFocused().ExplicitSelection()
	},
})

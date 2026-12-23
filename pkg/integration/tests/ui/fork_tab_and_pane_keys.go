package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkTabAndPaneKeys = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Real default keys: Tab and Shift+Tab move between side panes, h and l, Ctrl+PageDown, Ctrl+PageUp, t ] and t [ between tabs; in the main view Tab, h and l do nothing to the comparison, and the tab keys change it in Row and Text",
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
		cfg.GetUserConfig().Git.DiffRenderers = []config.DiffRendererConfig{
			{Type: "rawGit"},
			{Type: "builtin"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "one\ntwo\nthree\n")
		shell.Commit("first")
		// A staged change and an unstaged one in the same file, so that its built-in view has
		// all three comparisons.
		shell.UpdateFileAndAdd("notes.txt", "ONE\ntwo\nthree\n")
		shell.UpdateFile("notes.txt", "ONE\ntwo\nTHREE\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// Status has no tabs: h and l stay there, and the t menu does not list the tab keys.
		status := t.Views().Status().Focus()
		status.Press(config.Keybinding{"l"}).IsFocused()
		status.Press(config.Keybinding{"h"}).IsFocused()
		status.Press(config.Keybinding{"t"})
		t.ExpectPopup().Menu().Title(Equals("t"))
		t.Views().Menu().Content(DoesNotContain("Next tab").DoesNotContain("Previous tab")).PressEscape()
		status.IsFocused().Press(config.Keybinding{"<tab>"})

		// Side panes: Tab and Shift+Tab move between Files, Branches and back, and h, l, the tab keys
		// and t [ and t ] move between the tabs of Branches, Remotes and Tags.
		t.Views().Files().IsFocused().
			Press(config.Keybinding{"<tab>"})
		t.Views().Branches().IsFocused().
			Press(config.Keybinding{"<backtab>"})
		t.Views().Files().IsFocused().
			Press(config.Keybinding{"<tab>"})
		t.Views().Branches().IsFocused().
			Press(config.Keybinding{"l"})
		t.Views().Remotes().IsFocused().
			Press(config.Keybinding{"h"})
		t.Views().Branches().IsFocused().
			Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Remotes().IsFocused().
			Press(config.Keybinding{"<c-pgup>"})
		t.Views().Branches().IsFocused()
		pressTabPath(t, t.Views().Branches(), "t", "]")
		t.Views().Remotes().IsFocused()
		pressTabPath(t, t.Views().Remotes(), "t", "[")
		t.Views().Branches().IsFocused().
			Press(config.Keybinding{"<backtab>"})

		// Pane 0: Tab, Shift+Tab, h and l leave the focus and the comparison alone. The tab keys
		// move the comparison of the working file, in Row and in Text.
		t.Views().Files().IsFocused().
			NavigateToLine(Contains("notes.txt"))
		pressTabPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		t.Views().Files().PressEnter()

		committedWorking := t.Git().GetCommitHash("HEAD")[:8] + " vs Work"
		committedStaged := t.Git().GetCommitHash("HEAD")[:8] + " vs Stgd"
		stagedWorking := "Stgd vs Work"

		main := t.Views().Main()
		main.IsFocused().
			SelectedTab(Equals(committedWorking))
		for _, key := range []string{"<tab>", "<backtab>", "h", "l"} {
			main.Press(config.Keybinding{key}).
				IsFocused().
				SelectedTab(Equals(committedWorking))
		}

		main.Press(config.Keybinding{"<c-pgdown>"}).SelectedTab(Equals(committedStaged))
		main.Press(config.Keybinding{"<c-pgup>"}).SelectedTab(Equals(committedWorking))
		pressTabPath(t, main, "t", "]")
		main.SelectedTab(Equals(committedStaged))
		pressTabPath(t, main, "t", "[")
		main.SelectedTab(Equals(committedWorking))
		main.Press(config.Keybinding{"<c-pgup>"}).SelectedTab(Equals(stagedWorking))
		main.Press(config.Keybinding{"<c-pgdown>"}).SelectedTab(Equals(committedWorking))

		// In Text, Space toggles the mode. Tab and Shift+Tab still do nothing, h and l move the cursor
		// and the tab keys change the comparison.
		main.Press(config.Keybinding{"<space>"}).IsFocused()
		for _, key := range []string{"<tab>", "<backtab>", "h", "l"} {
			main.Press(config.Keybinding{key}).
				IsFocused().
				SelectedTab(Equals(committedWorking))
		}
		main.Press(config.Keybinding{"<c-pgdown>"}).SelectedTab(Equals(committedStaged))
		pressTabPath(t, main, "t", "]")
		main.SelectedTab(Equals(stagedWorking))
		pressTabPath(t, main, "t", "[")
		main.Press(config.Keybinding{"<c-pgup>"}).SelectedTab(Equals(committedWorking))
	},
})

// pressTabPath presses the first key of a command path on the view, then the rest in its menu.
func pressTabPath(t *TestDriver, view *ViewDriver, path ...string) {
	view.Press(config.Keybinding{path[0]})
	for _, key := range path[1:] {
		t.Views().Menu().Press(config.Keybinding{key})
	}
}

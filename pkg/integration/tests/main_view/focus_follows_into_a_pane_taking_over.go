package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FocusFollowsIntoAPaneTakingOver = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A comparison that gets its changes from outside is shown from the top of its diff, with the first change selected",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        120,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 40)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%02d", i+1)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")
		// Everything staged and nothing unstaged, so the staged comparison has all the changes
		// and the staged against working one has none.
		for i := range lines {
			lines[i] = strings.ToUpper(lines[i])
		}
		shell.UpdateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			Lines(
				Contains("M  file1").IsSelected(),
			).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<c-pgdown>"}).
			Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().
			SelectedTab(Equals("Stgd vs Work")).
			Content(Contains("No changes between Staged and Working"))

		// The index is reset outside lazygit, so the staged comparison empties and the
		// working one has everything: the comparison the view shows takes the changes over
		// with a diff that is new to it.
		t.Shell().RunCommand([]string{"git", "reset"})
		t.GlobalPress(keys.Universal.Refresh)
		t.Views().Main().
			IsFocused().
			SelectedTab(Equals("Stgd vs Work")).
			OriginY(0).
			SelectedLines(
				Contains("- line01"),
			)
	},
})

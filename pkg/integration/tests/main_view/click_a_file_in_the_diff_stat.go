package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ClickAFileInTheDiffStat = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Jump to a file of a commit's page by clicking its line in the list of the files that the commit changes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       30,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		cfg.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 600)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%03d", i+1)
		}
		// A long file at either end, so that the file jumped to is far below the
		// list and has a diff under it to scroll past.
		shell.CreateFileAndAdd("aaa.txt", strings.Join(lines, "\n")+"\n")
		shell.CreateFileAndAdd("dir/bbb.txt", "one\n")
		shell.CreateFileAndAdd("zzz.txt", strings.Join(lines, "\n")+"\n")
		shell.Commit("one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("one"))

		// The click below is at a line of the list, so the page has to open with the
		// lines this expects.
		t.Views().Main().
			TopLines(
				Contains("commit"),
				Contains("Author:"),
				Contains("Date:"),
				Equals(""),
				Contains("one"),
				Equals(""),
				Contains("3 files changed"),
				Contains("A aaa.txt"),
				Contains("A dir/bbb.txt"),
				Contains("A zzz.txt"),
			).
			Click(3, 9)

		// The click focuses the page, and the diff goes to the file clicked.
		t.Views().Main().
			IsFocused().
			TopVisibleLine(Contains("A zzz.txt ───")).
			SelectedLines(Contains("A zzz.txt ───"))

		// With the page focused there is a selection to move, and the click moves it to
		// the file, exactly as picking the file from the menu would.
		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<home>"})

		// The first file's heading begins on screen already, so the view stays where it
		// is; a jump only scrolls as far as it must once there is a selection to point
		// at the file with.
		t.Views().Main().
			TopVisibleLine(Contains("commit")).
			Click(3, 7).
			SelectedLines(
				Contains("A aaa.txt ───"),
			).
			TopVisibleLine(Contains("commit")).
			// The last file's is far below, so that one is scrolled to.
			Click(3, 9).
			SelectedLines(
				Contains("A zzz.txt ───"),
			).
			TopVisibleLine(Contains("A zzz.txt ───"))
	},
})

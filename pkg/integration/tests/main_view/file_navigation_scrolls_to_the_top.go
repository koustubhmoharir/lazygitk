package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var FileNavigationScrollsToTheTop = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Going to a file of a diff brings it to the top of the view, unless it is on screen already",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       20,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
		// More context than fits on screen, so that a long file's change is further
		// down than a screenful from the header naming the file.
		cfg.GetUserConfig().Git.DiffContextSize = 30
	},
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 100)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%03d", i+1)
		}
		long := strings.Join(lines, "\n") + "\n"
		longChanged := strings.Replace(long, "line100", "LINE100", 1)

		// Two long files with two short ones between them: the short ones are on screen
		// together, and there is enough diff below them to scroll to.
		shell.CreateFileAndAdd("aaa.txt", long)
		shell.CreateFileAndAdd("bbb.txt", "one\ntwo\nthree\n")
		shell.CreateFileAndAdd("ccc.txt", "one\ntwo\nthree\n")
		shell.CreateFileAndAdd("ddd.txt", long)
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("aaa.txt", longChanged)
		shell.UpdateFileAndAdd("bbb.txt", "one\nTWO\nthree\n")
		shell.UpdateFileAndAdd("ccc.txt", "one\nTWO\nthree\n")
		shell.UpdateFileAndAdd("ddd.txt", longChanged)
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Universal.FocusMainView)
		// A file below the viewport becomes the top of it, so that as much of the file
		// as possible is on screen. The page's headings are where a file begins.
		t.Views().Main().
			IsFocused().
			SelectionIsActive().
			// The first file's heading is on screen already, so only the selection moves.
			Press(config.Keybinding{"}"}).
			TopVisibleLine(Contains("commit")).
			SelectedLines(
				Contains("M aaa.txt ───"),
			).
			Press(config.Keybinding{"}"}).
			TopVisibleLine(Contains("M bbb.txt ───")).
			SelectedLines(
				Contains("M bbb.txt ───"),
			).
			// The next file is on screen already, so the view stays where it is and
			// only the selection moves.
			Press(config.Keybinding{"}"}).
			TopVisibleLine(Contains("M bbb.txt ───")).
			SelectedLines(
				Contains("M ccc.txt ───"),
			).
			// Going back to a file above the viewport brings that one to the top.
			Press(config.Keybinding{"{"}).
			Press(config.Keybinding{"{"}).
			TopVisibleLine(Contains("M aaa.txt ───")).
			SelectedLines(
				Contains("M aaa.txt ───"),
			).
			// The next files are short, so the one after them is on screen already, and the
			// view stays where it is while the selection moves to its heading.
			Press(config.Keybinding{"}"}).
			Press(config.Keybinding{"}"}).
			Press(config.Keybinding{"}"}).
			SelectedLines(
				Contains("M ddd.txt ───"),
			).
			TopVisibleLine(Contains("M bbb.txt ───")).
			SelectedLineIsVisible()
	},
})

package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ShowAnotherLongDiffAfterScrollingFarDown = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Selecting another commit shows its diff when the main view is scrolled far down a long diff on a commit's page",
	ExtraCmdArgs: []string{},
	Skip:         false,
	Width:        100,
	Height:       20,
	SetupConfig: func(cfg *config.AppConfig) {
		shared.UseDefaultKeymap(cfg)
	},
	SetupRepo: func(shell *Shell) {
		// Long, but under the 1000 changed lines a built-in diff is shown for: a file of
		// more lines than that is only a line saying why it is not shown.
		lines := make([]string, 900)
		for i := range lines {
			lines[i] = fmt.Sprintf("line%04d", i+1)
		}
		long := strings.Join(lines, "\n") + "\n"

		shell.CreateFileAndAdd("first.txt", long)
		shell.Commit("first commit")
		shell.CreateFileAndAdd("second.txt", long)
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second commit")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(config.Keybinding{"<end>"}).
			SelectedLines(Contains("+ line0900")).
			Press(keys.Universal.Return)

		t.Views().Commits().
			IsFocused().
			SelectNextItem().
			SelectedLine(Contains("first commit"))

		t.Views().Main().
			Content(Contains("A first.txt ───"))
	},
})

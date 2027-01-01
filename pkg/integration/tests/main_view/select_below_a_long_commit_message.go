package main_view

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SelectBelowALongCommitMessage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A commit whose change is below a very long commit message: a jump to the change finds and selects it, and a commit with no change selects its header",
	ExtraCmdArgs: []string{},
	Skip:         false,
	// A short terminal, so that the message below is longer than a render is asked to
	// read, and the diff under it is only reached by reading on.
	Width:  100,
	Height: 20,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("first commit")

		body := make([]string, 1000)
		for i := range body {
			body[i] = fmt.Sprintf("message line %d", i+1)
		}
		shell.UpdateFileAndAdd("file1", "one\nTWO\nthree\n")
		shell.Commit("a commit with a great deal to say\n\n" + strings.Join(body, "\n"))

		shell.EmptyCommit("nothing to see here")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// A commit with no change has nothing to select but its own header, which is where the
		// cursor sits on the commit's page.
		t.Views().Commits().
			Focus().
			Lines(
				Contains("nothing to see here").IsSelected(),
				Contains("a commit with a great deal to say"),
				Contains("first commit"),
			).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("commit "),
			).
			PressEscape()

		// The commit below it has a change, a thousand lines further down than a render
		// reads by itself. The pane reads on until it knows, rather than taking the
		// answer from the commit before it or waiting for the user to scroll.
		t.Views().Commits().
			IsFocused().
			SelectNextItem().
			Press(keys.Universal.FocusMainView)

		// The page reads a file only when the view scrolls near it, but a jump reads what it
		// needs, so the next change is found and selected from the top of the page.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("commit "),
			).
			Press(config.Keybinding{"]"}).
			SelectedLines(
				Contains("- two"),
			)
	},
})

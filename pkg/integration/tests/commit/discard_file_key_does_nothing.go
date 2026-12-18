package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DiscardFileKeyDoesNothing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x does nothing in the Commit files list: discarding a file's changes from a commit has no key, and the commit is left as it is",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("file1", "file1 changed\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("file1").IsSelected(),
			).
			NavigateToLine(Contains("file1")).
			Press(config.Keybinding{"x"})

		// No prompt, and the file is still changed in the commit.
		t.Views().Confirmation().IsInvisible()
		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("M file1").IsSelected(),
			)
		t.Views().Commits().
			Lines(
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			)
	},
})

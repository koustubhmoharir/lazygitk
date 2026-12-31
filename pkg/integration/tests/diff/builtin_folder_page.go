package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A folder selected in Files, with the built-in view, shows a page of its changed files: the heading, the list with its totals, and each file's diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("src/a.txt", notesWith("changed five", "line 15"))
		shell.CreateFile("src/c.txt", "new file\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("src"))
		pressEditPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		t.Views().Files().PressEnter()

		t.Views().Main().
			IsFocused().
			SelectedTab(MatchesRegexp(`^[0-9a-f]{8} vs Work$`)).
			Content(Contains("src").DoesNotContain("No changes")).
			Content(Contains("a.txt")).
			Content(Contains("c.txt")).
			Content(Contains("changed five"))

		// Ctrl+PageDown shows Committed and Staged, where nothing is staged: the page says so in one line,
		// with no list and no file.
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().
			Content(Contains("No changes between Committed and Staged")).
			Content(DoesNotContain("a.txt"))

		// Staged and Working lists what is not staged.
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().
			Content(Contains("a.txt")).
			Content(Contains("c.txt"))
	},
})

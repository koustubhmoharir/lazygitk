package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffReviewReadOnly = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "The first click chooses the read-only column, and keyboard entry returns to the editable right side",
	SetupConfig: setupWideBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("words.txt", "alpha\nold\nend\n")
		shell.Commit("first")
		shell.UpdateFile("words.txt", "alpha\nnew\nend\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		files := t.Views().Files().IsFocused().NavigateToLine(Contains("words.txt"))
		pressEditPath(t, files, "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		main := t.Views().Main().Content(Contains("│"))
		main.Click(3, 1)
		main.IsFocused()
		t.Views().Options().Content(Contains("Read only"))
		main.PressEnter()
		t.ExpectToast(Equals("Disabled: This side is read-only"))
		main.IsFocused()
		main.PressEscape()
		files.IsFocused().PressEnter()
		main.IsFocused().PressEnter()
		t.Views().DiffEditor().IsFocused()
	},
})

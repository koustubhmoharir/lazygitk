package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTitleOfARenamedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "The title of a renamed file's diff names the old path too, in a commit's diff, in a working file's comparison with the commit, and in the editor",
	SetupConfig: setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("one.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")
		shell.RenameFileInGit("one.txt", "two.txt")
		shell.UpdateFileAndAdd("two.txt", notesWith("changed five", "line 15"))
		shell.Commit("rename one")
		shell.RenameFileInGit("two.txt", "three.txt")
		shell.UpdateFile("three.txt", notesWith("changed five", "changed fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "three.txt")
		main := t.Views().Main()
		main.PathInTitle(Equals("two.txt → three.txt")).
			NavigateToLine(Contains("+ changed fifteen")).
			PressEnter()
		t.Views().DiffEditor().IsFocused().
			PathInTitle(Equals("two.txt → three.txt")).
			PressEscape()

		// Both of the staged and the working version have the new path.
		main.IsFocused().
			Press(config.Keybinding{"<c-pgup>"}).
			PathInTitle(Equals("three.txt")).
			Press(config.Keybinding{"<c-pgup>"}).
			PathInTitle(Equals("two.txt → three.txt")).
			PressEscape()

		t.Views().Commits().Focus().
			NavigateToLine(Contains("rename one")).
			PressEnter()
		t.Views().CommitFiles().IsFocused().
			SelectedLine(Contains("one.txt → two.txt"))
		main.PathInTitle(Equals("one.txt → two.txt"))
	},
})

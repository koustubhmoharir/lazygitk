package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditStageRapid = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "F6, x and Ctrl+S typed quickly stage the selected change of a file whose path has a space, and leave its other change unstaged",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("my dir")
		shell.CreateFileAndAdd("my dir/my notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")
		shell.UpdateFile("my dir/my notes.txt", notesWith("changed five", "changed fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "my notes.txt")
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().SelectedTab(Equals("Stgd vs Work"))

		t.Views().Main().NavigateToLine(Contains("- line 15"))
		t.Views().Main().
			Press(config.Keybinding{"<shift+down>"}).
			SelectedLines(Contains("- line 15"), Contains("+ changed fifteen")).
			PressRapidly(config.Keybinding{"<f6>"}, config.Keybinding{"x"}, config.Keybinding{"<c-s>"})

		dumpToFile(t, "git show ':my dir/my notes.txt'", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals(notesWith("line 5", "changed fifteen")))
		t.FileSystem().FileContent("my dir/my notes.txt", Equals(notesWith("changed five", "changed fifteen")))
		t.Views().Main().
			Content(Contains("+ changed five").DoesNotContain("+ changed fifteen"))
	},
})

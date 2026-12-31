package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeCommitNoEditor = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The built-in diff of a commit's file has no editor: Enter on its diff does nothing, and the diff stays in the main view",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")
		shell.UpdateFileAndAdd("notes.txt", notesWith("changed five", "line 15"))
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			NavigateToLine(Contains("second")).
			PressEnter()
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("notes.txt")).
			PressEnter()
		t.Views().Main().IsFocused()
		t.Views().Main().Content(Contains("+ changed five"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().Main().IsFocused().Title(DoesNotContain("Editing"))
		t.Views().Main().Content(Contains("+ changed five"))
	},
})

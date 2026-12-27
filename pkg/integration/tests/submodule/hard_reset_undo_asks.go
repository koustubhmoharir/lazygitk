package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var HardResetUndoAsks = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Redoing an undone commit, a hard reset, asks about a submodule that only has untracked files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(*config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		setupFollowedSubmodule(shell)
		shell.CreateFile("lib/untracked", "untracked\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			Press(keys.Universal.Undo)
		t.ExpectPopup().Confirmation().
			Title(Equals("Undo")).
			Content(Contains("soft reset")).
			Confirm()
		t.Views().Files().Content(Contains("lib"))

		t.Views().Commits().Focus().
			Press(keys.Universal.Redo)
		t.ExpectPopup().Menu().
			Title(Equals("Redo")).
			Select(Contains("Keep submodule changes")).
			Confirm()

		t.Views().Commits().
			TopLines(Contains("update submodule"))
		t.FileSystem().
			FileContent("lib/untracked", Equals("untracked\n")).
			FileContent("lib/file", Equals("v2\n"))
	},
})

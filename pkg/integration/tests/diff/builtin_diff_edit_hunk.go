package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditHunk = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x takes a whole selected hunk of the built-in view: the hunk's committed lines come back into the working file, and the other hunk stays changed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("changed five", "changed fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")

		// The hunk around line 5 is selected, and x takes it back to the committed lines. The hunk at
		// line 15 stays as it was.
		t.Views().Main().NavigateToLine(Contains("- line 5"))
		t.Views().Main().Press(config.Keybinding{"b"})
		t.Views().Main().SelectedLines(Contains("- line 5"), Contains("+ changed five"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(DoesNotContain("- line 5"))
		// The selection goes on to the next change, so that x can be pressed again.
		t.Views().Main().SelectedLines(Contains("- line 15"), Contains("+ changed fifteen"))

		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("line 5", "changed fifteen")))
	},
})

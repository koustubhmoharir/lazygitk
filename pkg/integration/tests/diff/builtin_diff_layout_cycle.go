package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLayoutCycle = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d s cycles the built-in view's layout from automatic to side by side, to inline and back to automatic, and the t d menu names the current layout",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupWideBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("line 5", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")

		// The layout starts automatic, which is side by side in this pane.
		t.Views().Main().Press(config.Keybinding{"t"})
		t.Views().Menu().Press(config.Keybinding{"d"})
		t.ExpectPopup().Menu().ContainsLines(Contains("Layout: automatic"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.ExpectToast(Equals("Diff layout: side by side"))
		t.Views().Main().Content(Contains("│"))

		// Inline is the next layout, and the rows are one after the other again.
		pressEditPath(t, t.Views().Main(), "t", "d", "s")
		t.ExpectToast(Equals("Diff layout: inline"))
		t.Views().Main().
			Content(Contains("- line 15")).
			Content(DoesNotContain("│"))

		// Automatic comes back, and the pane's width chooses side by side again.
		pressEditPath(t, t.Views().Main(), "t", "d", "s")
		t.ExpectToast(Equals("Diff layout: automatic"))
		t.Views().Main().Content(Contains("│"))
	},
})

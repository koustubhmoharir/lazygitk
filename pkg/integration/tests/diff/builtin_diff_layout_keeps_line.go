package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffLayoutKeepsLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "t d s and a change of the pane's width keep the selected line of the built-in view, and keep an unsaved edit that u u still undoes",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupWideBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", notesWith("line 5", "line 15"))
		shell.Commit("first")

		shell.UpdateFile("notes.txt", notesWith("changed five", "unstaged fifteen"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().NavigateToLine(Contains("changed five"))

		// x takes the committed line back, as an unsaved edit. The selection moves on to the next change,
		// which is the line of the other change, as it does inline.
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().SelectedLine(Contains("unstaged fifteen"))

		// The cycle goes from automatic, side by side here, to side by side, to inline and back to automatic.
		pressEditPath(t, t.Views().Main(), "t", "d", "s")
		t.ExpectToast(Equals("Diff layout: side by side"))
		t.Views().Main().SelectedLine(Contains("unstaged fifteen"))
		pressEditPath(t, t.Views().Main(), "t", "d", "s")
		t.ExpectToast(Equals("Diff layout: inline"))
		t.Views().Main().SelectedLine(MatchesRegexp(`line 15|unstaged fifteen`))
		pressEditPath(t, t.Views().Main(), "t", "d", "s")
		t.ExpectToast(Equals("Diff layout: automatic"))
		t.Views().Main().SelectedLine(Contains("unstaged fifteen"))

		// A change of the pane's width draws the rows again, which keeps the selected line and the unsaved edit.
		t.Views().Main().Press(config.Keybinding{"+"})
		t.Views().Main().SelectedLine(Contains("unstaged fifteen")).Content(Contains("│"))
		t.Views().Main().Press(config.Keybinding{"-"})
		t.Views().Main().SelectedLine(Contains("unstaged fifteen"))

		// The edit is still unsaved, and u u takes it back.
		pressEditPath(t, t.Views().Main(), "u", "u")
		t.Views().Main().Content(Contains("changed five"))
		t.FileSystem().FileContent("notes.txt", Equals(notesWith("changed five", "unstaged fifteen")))
	},
})

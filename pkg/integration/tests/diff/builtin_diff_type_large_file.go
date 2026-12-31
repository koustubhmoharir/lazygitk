package diff

import (
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// largeNotes is the content of notes.txt above lines enough for more than two megabytes.
func largeNotes(line5 string) string {
	return notesWith(line5, "line 15") + "\n" + strings.Repeat("a line of a large file\n", 100000)
}

var BuiltinDiffTypeLargeFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A file of more than two megabytes is shown in the built-in diff, and typed text in it can be undone and saved from the diff",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", largeNotes("line 5"))
		shell.Commit("first")
		shell.UpdateFile("notes.txt", largeNotes("line five"))
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openEditorOn(t, Contains("+ line five"))
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Press(config.Keybinding{"Y"})
		t.Views().DiffEditor().Content(Contains("XYline five"))

		// The reviewed diff is still the built-in one, where undo and saving work.
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().Content(Contains("+ XYline five"))
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.Views().Main().Content(Contains("+ line five"))
		pressEditPath(t, t.Views().Main(), "z", "r")
		t.Views().Main().Content(Contains("+ XYline five"))
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.Views().Main().Subtitle(DoesNotContain("unsaved"))
		t.FileSystem().FileContent("notes.txt", Equals(largeNotes("XYline five")))
	},
})

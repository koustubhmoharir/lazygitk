package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeStagedColumns = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Staged and Working is edited side by side in a narrow pane too. A click in a column edits that side, and a drag into the other column doesn't switch sides",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "alpha\nbeta\n")
		shell.Commit("first")
		shell.UpdateFile("notes.txt", "alpha\nworking\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().Press(config.Keybinding{"<c-pgdown>"})
		t.Views().Main().
			NavigateToLine(Contains("+ working")).
			Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().
			IsFocused().
			Content(MatchesRegexp(`2 beta +│2 working`))

		// The first column is the staged side: its text starts after the line number.
		t.Views().DiffEditor().Click(2, 1)
		t.Views().DiffEditor().Press(config.Keybinding{"S"})
		t.Views().DiffEditor().Content(MatchesRegexp(`2 Sbeta +│2 working`))

		// The drag ends in the working column, so the selection ends at the last place in the staged one.
		t.Views().DiffEditor().Drag(2, 1, 60, 1)
		t.Views().DiffEditor().Press(config.Keybinding{"X"})
		t.Views().DiffEditor().Content(MatchesRegexp(`│2 working`))
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Contains("X").DoesNotContain("working"))
		t.FileSystem().FileContent("notes.txt", Equals("alpha\nworking\n"))
	},
})

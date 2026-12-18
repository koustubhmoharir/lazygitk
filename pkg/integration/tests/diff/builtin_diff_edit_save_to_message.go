package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffEditSaveToMessage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "When the only changed file is saved back to its committed content, the view is given a message in place of the file's render; input must not stay blocked: the keys that follow still move the focus",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "one\n")
		shell.Commit("first")
		shell.UpdateFile("notes.txt", "two\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openBuiltinWorkingFile(t, "notes.txt")

		// x on every row takes the committed line, so the working file matches HEAD.
		t.Views().Main().NavigateToLine(Contains("- one"))
		pressEditPath(t, t.Views().Main(), "t", "h", "r")
		t.Views().Main().Press(config.Keybinding{"<down>"})
		t.Views().Main().SelectedLines(Contains("- one"), Contains("+ two"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Content(Contains("No changes between Committed and Working"))

		// Saving leaves no changed files, so the view is given "No changed files" instead of a diff.
		t.Views().Main().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("notes.txt", Equals("one\n"))
		t.Views().Main().Content(Contains("No changed files"))

		// The view is not blocked: the focus moves to Commits.
		t.Views().Commits().Focus()
		t.Views().Commits().IsFocused()
	},
})

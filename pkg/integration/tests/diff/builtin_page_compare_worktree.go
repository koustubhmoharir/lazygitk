package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinPageCompareWorktree = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A folder compared with the working tree, with the built-in view, shows a page of the changed files under it: Enter opens a file to edit it, and Escape asks about unsaved edits before going back to the page",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCommitViewReviewConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/a.txt", notesWith("line 5", "line 15"))
		shell.CreateFileAndAdd("other.txt", "other\n")
		shell.Commit("first")

		shell.UpdateFile("src/a.txt", notesWith("changed five", "unstaged fifteen"))
		shell.UpdateFile("other.txt", "other changed\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		hash := t.Git().GetCommitHash("HEAD")
		t.Views().Files().Focus().NavigateToLine(Contains("src")).Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"c"})
		t.ExpectPopup().Prompt().Title(Equals("Compare src with commit:")).Type(hash[:7]).Confirm()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("src")).
			Press(keys.Universal.FocusMainView)
		main := t.Views().Main().
			IsFocused().
			Content(Contains("changed five")).
			Content(DoesNotContain("other changed"))

		// Enter opens the file to edit it. Taking a line into Working leaves an unsaved edit, which Escape asks about.
		main.NavigateToLine(Contains("changed five")).PressEnter()
		t.Views().CommitFiles().SelectedLine(Contains("a.txt"))
		main.IsFocused().NavigateToLine(Contains("- line 15")).Press(config.Keybinding{"x"})
		main.PressEscape()
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Content(Contains("Save the changes to the working file?")).Select(Contains("Keep editing")).Confirm()
		main.IsFocused().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("src/a.txt", Equals(notesWith("changed five", "line 15\nunstaged fifteen")))

		// Escape goes back to the folder's page, where the file was opened from.
		main.PressEscape()
		main.IsFocused().Content(Contains("changed five"))
		t.Views().CommitFiles().SelectedLine(Contains("src"))
	},
})

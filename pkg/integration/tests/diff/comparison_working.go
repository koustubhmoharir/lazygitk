package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ComparisonWorking = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Compare a commit with Working, browse its file and restore it without changing the index",
	SetupConfig: setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("notes.txt", "committed\n")
		shell.Commit("original")
		shell.UpdateFileAndAdd("notes.txt", "staged\n")
		shell.UpdateFile("notes.txt", "working\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().NavigateToLine(Contains("original")).Press(config.Keybinding{"d"})
		t.GlobalPress(config.Keybinding{"w"})
		t.Views().CommitFiles().IsFocused().NavigateToLine(Contains("notes.txt")).PressEnter()
		t.Views().Main().IsFocused().Content(Contains("committed")).Content(Contains("working")).PressEscape()
		t.Views().CommitFiles().IsFocused().Press(config.Keybinding{"x"})
		t.ExpectPopup().Confirmation().Title(Contains("Restore")).Content(Contains("notes.txt")).Confirm()
		t.FileSystem().FileContent("notes.txt", Equals("committed\n"))
		dumpToFile(t, "git show :notes.txt", "index-notes.txt")
		t.FileSystem().FileContent("index-notes.txt", Equals("staged\n"))
		hash := t.Git().GetCommitHash("HEAD")
		t.Views().CommitFiles().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of " + hash[:8] + " with Work.")).Confirm()
		t.Views().Commits().IsFocused()
	},
})

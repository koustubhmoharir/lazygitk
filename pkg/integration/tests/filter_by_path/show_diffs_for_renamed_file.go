package filter_by_path

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowDiffsForRenamedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter commits by file path for a file that was renamed, and verify that it shows the diffs correctly",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("oldFile", "a\nb\nc\n")
		shell.Commit("add old file")
		shell.UpdateFileAndAdd("oldFile", "x\nb\nc\n")
		shell.Commit("update old file")
		shell.CreateFileAndAdd("unrelatedFile", "content of unrelated file\n")
		shell.Commit("add unrelated file")
		shell.RenameFileInGit("oldFile", "newFile")
		shell.Commit("rename file")
		shell.UpdateFileAndAdd("newFile", "y\nb\nc\n")
		shell.UpdateFileAndAdd("unrelatedFile", "updated content of unrelated file\n")
		shell.Commit("update both files")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("update both files").IsSelected(),
				Contains("rename file"),
				Contains("add unrelated file"),
				Contains("update old file"),
				Contains("add old file"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  M newFile"),
				Equals("  M unrelatedFile"),
			).
			SelectNextItem().
			Press(keys.Universal.FilteringMenu)

		t.ExpectPopup().Menu().Title(Equals("Filter the log")).
			Select(Contains("Filter by newFile")).Confirm()

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("update both files").IsSelected(),
				Contains("rename file"),
				Contains("update old file"),
				Contains("add old file"),
			)

		t.Views().Main().
			Content(Contains("update both files")).
			ContainsLines(
				Contains("1 file changed +1 -1"),
				Contains("M newFile  +1 -1 +-"),
			).
			ContainsLines(
				Contains("- x"),
				Contains("+ y"),
				Contains("2 2   b"),
				Contains("3 3   c"),
			)

		t.Views().Commits().SelectNextItem()

		// A rename without changes is shown as one line saying so, with the old and new names.
		t.Views().Main().
			Content(Contains("rename file")).
			ContainsLines(
				Contains("1 file changed +0 -0"),
				Contains("R oldFile → newFile  +0 -0"),
			).
			Content(Contains("Renamed without changes"))

		t.Views().Commits().SelectNextItem()

		t.Views().Main().
			Content(Contains("update old file")).
			ContainsLines(
				Contains("1 file changed +1 -1"),
				Contains("M oldFile  +1 -1 +-"),
			).
			ContainsLines(
				Contains("- a"),
				Contains("+ x"),
				Contains("2 2   b"),
				Contains("3 3   c"),
			)

		t.Views().Commits().
			Press(keys.Universal.RangeSelectUp).
			Press(keys.Universal.RangeSelectUp)

		t.Views().Main().
			Content(Contains("Showing diff for range")).
			ContainsLines(
				Contains("1 file changed +1 -1"),
				Contains("R oldFile → newFile  +1 -1"),
			).
			ContainsLines(
				Contains("- a"),
				Contains("+ y"),
				Contains("2 2   b"),
				Contains("3 3   c"),
			)
	},
})

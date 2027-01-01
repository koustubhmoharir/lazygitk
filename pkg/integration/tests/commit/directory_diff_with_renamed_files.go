package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DirectoryDiffWithRenamedFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Selecting a directory in the commit files panel shows the renames of files that were moved into or out of it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("dir")
		shell.CreateDir("dir/nested")
		shell.CreateFileAndAdd("file1", "file1 content\n")
		shell.CreateFileAndAdd("dir/file2", "file2 content\n")
		shell.CreateFileAndAdd("dir/nested/file3", "file3 content\n")
		shell.Commit("initial commit")
		shell.RenameFileInGit("file1", "dir/file1")
		shell.RenameFileInGit("dir/file2", "dir/file2-renamed")
		shell.RenameFileInGit("dir/nested/file3", "file3")
		shell.Commit("move files")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("move files").IsSelected(),
				Contains("initial commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  ▼ dir"),
				Equals("    R file1 → file1"),
				Equals("    R file2 → file2-renamed"),
				Equals("  R dir/nested/file3 → file3"),
			)

		// The page of the root lists each rename, with no change to its content.
		t.Views().Main().
			Content(Contains("R file1 → dir/file1")).
			Content(Contains("R dir/file2 → dir/file2-renamed")).
			Content(Contains("R dir/nested/file3 → file3")).
			Content(Contains("Renamed without changes"))

		t.Views().CommitFiles().
			SelectNextItem().
			SelectedLine(Equals("  ▼ dir"))

		t.Views().Main().
			Content(Contains("R file1 → dir/file1")).
			Content(Contains("R dir/file2 → dir/file2-renamed")).
			Content(Contains("R dir/nested/file3 → file3")).
			Content(Contains("Renamed without changes"))

		t.Views().CommitFiles().
			SelectNextItem().
			SelectedLine(Equals("    R file1 → file1"))

		// A file that was only renamed is shown as Git's own diff, which names the renames.
		t.Views().Main().ContainsLines(
			Equals("diff --git a/file1 b/dir/file1"),
			Equals("similarity index 100%"),
			Equals("rename from file1"),
			Equals("rename to dir/file1"),
		)
	},
})

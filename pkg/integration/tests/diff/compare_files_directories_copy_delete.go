package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesDirectoriesCopyDelete = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x in the list of n d copies files either way and deletes them, each after a confirmation: of one file, of a directory under a glob filter and of a range; cancelling changes nothing, an item with nothing to do is crossed out, a file that changed since the confirmation is left alone, and the directories are compared again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCompareFilesConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFile("left/a.txt", "left a\n")
		shell.CreateFile("right/a.txt", "right a\n")
		shell.CreateFile("left/dir/note.md", "note\n")
		shell.CreateFile("left/dir/one.txt", "one\n")
		shell.CreateFile("left/dir/two.txt", "left two\n")
		shell.CreateFile("right/dir/two.txt", "right two\n")
		shell.CreateFile("left/dir/same.txt", "same\n")
		shell.CreateFile("right/dir/same.txt", "same\n")
		shell.CreateFile("right/new.txt", "new\n")
		shell.CreateFile("left/old/gone.txt", "gone\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		compareDirectories(t, "left", "right")

		fileMenu := func() *MenuDriver {
			t.Views().DirDiff().IsFocused().Press(config.Keybinding{"x"})
			return t.ExpectPopup().Menu().Title(Equals("Copy or delete files"))
		}
		all := []*TextMatcher{
			Contains("▼ /"),
			Contains("M a.txt"),
			Contains("▼ dir"),
			Contains("D note.md"),
			Contains("D one.txt"),
			Contains("M two.txt"),
			Contains("A new.txt"),
			Contains("▼ old"),
			Contains("D gone.txt"),
		}
		t.Views().DirDiff().IsFocused().Lines(all...)

		// An item with nothing to do says why.
		t.Views().DirDiff().NavigateToLine(Contains("new.txt"))
		fileMenu().Select(Contains("Copy left to right (left → right)")).Confirm()
		t.ExpectToast(Contains("No selected file is on the left"))
		t.Views().Menu().PressEscape()

		// Cancelling changes nothing.
		t.Views().DirDiff().NavigateToLine(Contains("a.txt"))
		fileMenu().Select(Contains("Copy right to left (right → left)")).Confirm()
		t.ExpectPopup().Confirmation().Title(Equals("Copy right to left (right → left)")).
			Content(Contains("Copy a.txt into ").Contains("Existing files that are overwritten: 1.").Contains("can't be undone")).
			Cancel()
		t.FileSystem().FileContent("left/a.txt", Equals("left a\n"))
		t.Views().DirDiff().Lines(all...)

		// A file that changed after the confirmation was asked is left alone.
		fileMenu().Select(Contains("Delete from right")).Confirm()
		t.Shell().UpdateFile("right/a.txt", "right a, changed\n")
		t.ExpectPopup().Confirmation().Title(Equals("Delete from right (right)")).
			Content(Contains("Delete a.txt from ")).
			Confirm()
		t.ExpectPopup().Alert().Title(Equals("Delete from right (right)")).
			Content(Contains("Files deleted: 0.").Contains("Failed or changed: 1.").Contains("changed since the confirmation")).
			Confirm()
		t.FileSystem().FileContent("right/a.txt", Equals("right a, changed\n"))

		// One file each way. The entry that took its place is selected.
		fileMenu().Select(Contains("Copy left to right")).Confirm()
		t.ExpectPopup().Confirmation().Title(Contains("Copy left to right")).Content(Contains("Copy a.txt into ")).Confirm()
		t.ExpectToast(Equals("Files copied: 1."))
		t.FileSystem().FileContent("right/a.txt", Equals("left a\n"))
		t.Views().DirDiff().Content(DoesNotContain("a.txt")).SelectedLine(Contains("dir"))

		t.Views().DirDiff().NavigateToLine(Contains("new.txt"))
		fileMenu().Select(Contains("Copy right to left")).Confirm()
		t.ExpectPopup().Confirmation().Title(Contains("Copy right to left")).
			Content(Contains("No existing file is overwritten.")).
			Confirm()
		t.ExpectToast(Equals("Files copied: 1."))
		t.FileSystem().FileContent("left/new.txt", Equals("new\n"))
		t.Views().DirDiff().Content(DoesNotContain("new.txt"))

		// A folder stands for the files in it that the filter shows.
		pressEditPath(t, t.Views().DirDiff(), "w", "g")
		t.ExpectPopup().Prompt().Title(Equals("Filter files by pattern:")).Type("*.txt").Confirm()
		t.Views().DirDiff().NavigateToLine(Contains("▼ dir"))
		fileMenu().Select(Contains("Copy left to right")).Confirm()
		t.ExpectPopup().Confirmation().Title(Contains("Copy left to right")).
			Content(Contains("Copy 2 files into ").
				Contains("dir/one.txt").Contains("dir/two.txt").DoesNotContain("note.md").DoesNotContain("same.txt").
				Contains("Existing files that are overwritten: 1.").
				Contains("A directory stands for the files")).
			Confirm()
		t.ExpectToast(Equals("Files copied: 2."))
		t.FileSystem().FileContent("right/dir/one.txt", Equals("one\n"))
		t.FileSystem().FileContent("right/dir/two.txt", Equals("left two\n"))
		t.FileSystem().PathNotPresent("right/dir/note.md")
		t.Views().DirDiff().PressEscape()
		t.Views().DirDiff().IsFocused().Lines(
			Contains("▼ /"),
			Contains("▼ dir"),
			Contains("D note.md"),
			Contains("▼ old"),
			Contains("D gone.txt"),
		)

		// A range is deleted, with the folder that this empties.
		t.Views().DirDiff().NavigateToLine(Contains("note.md")).
			Press(config.Keybinding{"<s-down>"}).
			Press(config.Keybinding{"<s-down>"})
		fileMenu().Select(Contains("Delete from right")).Confirm()
		t.ExpectToast(Contains("No selected file is on the right"))
		t.Views().Menu().Press(config.Keybinding{"L"})
		t.ExpectPopup().Confirmation().Title(Equals("Delete from left (left)")).
			Content(Contains("Delete 2 files from ").Contains("dir/note.md").Contains("old/gone.txt").
				Contains("Directories that this leaves empty are removed too.")).
			Confirm()
		t.ExpectToast(Equals("Files deleted: 2."))
		t.FileSystem().PathNotPresent("left/old")
		t.FileSystem().PathNotPresent("left/dir/note.md")
		t.FileSystem().PathPresent("left/dir/same.txt")
		t.Views().DirDiff().IsFocused().Content(Contains("No differences"))
	},
})

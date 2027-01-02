package diff

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesDirectories = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n d compares two directories of a repository: their differing files are listed as a tree beside the diff, both sides of a file are edited and saved, a missing file is created, going back to the list with unsaved edits asks first, F5 compares again, the list is filtered, a link is shown as git's diff, and Escape goes back to Status after a confirmation",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCompareFilesConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFile("left/a.txt", "left a\nshared\n")
		shell.CreateFile("right/a.txt", "right a\nshared\n")
		shell.CreateFile("left/deep/er/only.txt", "only left\n")
		shell.CreateFile("right/new.txt", "only right\n")
		shell.CreateFile("left/same.txt", "same\n")
		shell.CreateFile("right/same.txt", "same\n")
		shell.RunShellCommand("ln -s deep left/link && ln -s elsewhere right/link")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		compareDirectories(t, "left", "right")

		t.Views().DirDiff().IsFocused().
			Title(Equals("left ↔ right")).
			Lines(
				Contains("▼ /").IsSelected(),
				Contains("M a.txt"),
				Contains("▼ deep/er"),
				Contains("D only.txt"),
				Contains("M link"),
				Contains("A new.txt"),
			)
		t.Views().Files().IsInvisible()
		t.Views().Status().IsInvisible()
		t.Views().Main().Content(Contains("1 added, 1 deleted, 2 modified"))

		// Enter closes and opens a folder, whose summary the diff shows.
		t.Views().DirDiff().NavigateToLine(Contains("deep/er")).PressEnter()
		t.Views().DirDiff().Content(DoesNotContain("only.txt"))
		t.Views().Main().Content(Contains("deep/er/").Contains("0 added, 1 deleted, 0 modified"))
		t.Views().DirDiff().PressEnter()

		// A link is shown as git's diff of the link, though it leads to a directory.
		t.Views().DirDiff().NavigateToLine(Contains("link"))
		t.Views().Main().Content(Contains("-deep").Contains("+elsewhere"))
		t.Views().DirDiff().PressEnter()
		t.Views().Main().IsFocused().PressEnter()
		t.ExpectToast(Contains("can't be edited"))
		t.Views().Main().IsFocused().PressEscape()

		// Both sides of a file are edited and saved.
		t.Views().DirDiff().IsFocused().NavigateToLine(Contains("a.txt")).PressEnter()
		t.Views().Main().IsFocused().PressEnter()
		t.Views().DiffEditor().IsFocused().
			Title(Equals("left/a.txt ↔ right/a.txt")).
			Press(config.Keybinding{"R"}).
			Press(config.Keybinding{"<c-s>"}).
			Press(config.Keybinding{"<f6>"}).
			Press(config.Keybinding{"L"}).
			Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("left/a.txt", Equals("Lleft a\nshared\n"))
		t.FileSystem().FileContent("right/a.txt", Equals("Rright a\nshared\n"))

		// Unsaved edits are asked about on the way back to the list, by Escape or by the mouse.
		t.Views().DiffEditor().Press(config.Keybinding{"Z"}).PressEscape()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Content(Contains("Save the changes to left/a.txt?")).
			Select(Contains("Keep editing")).Confirm()
		t.Views().Main().IsFocused().Title(Equals("left/a.txt* ↔ right/a.txt"))
		t.Views().DirDiff().Click(3, 5)
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Content(Contains("Save the changes to left/a.txt?")).
			Select(Contains("Keep editing")).Confirm()
		t.Views().Main().IsFocused().Title(Equals("left/a.txt* ↔ right/a.txt"))
		t.Views().DirDiff().Lines(
			Contains("▼ /"),
			Contains("M a.txt").IsSelected(),
			Contains("▼ deep/er"),
			Contains("D only.txt"),
			Contains("M link"),
			Contains("A new.txt"),
		)
		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Content(Contains("Save the changes to left/a.txt?")).
			Select(Contains("Discard")).Confirm()
		t.Views().DirDiff().IsFocused()
		t.FileSystem().FileContent("left/a.txt", Equals("Lleft a\nshared\n"))

		// Saving the missing side creates the file and the directories above it.
		t.Views().DirDiff().NavigateToLine(Contains("only.txt")).PressEnter()
		t.Views().Main().IsFocused().PressEnter()
		t.Views().DiffEditor().IsFocused().
			Press(config.Keybinding{"N"}).
			Press(config.Keybinding{"<c-s>"}).
			PressEscape()
		t.FileSystem().FileContent("right/deep/er/only.txt", Equals("N"))
		t.Views().Main().IsFocused().PressEscape()
		t.Views().DirDiff().IsFocused().Lines(
			Contains("▼ /"),
			Contains("M a.txt"),
			Contains("▼ deep/er"),
			Contains("M only.txt").IsSelected(),
			Contains("M link"),
			Contains("A new.txt"),
		)

		// An entry whose sides became equal stays until the directories are compared again.
		t.Shell().UpdateFile("right/deep/er/only.txt", "only left\n")
		t.Shell().CreateFile("right/later.txt", "later\n")
		t.Views().DirDiff().NavigateToLine(Contains("new.txt")).Press(config.Keybinding{"<f5>"})
		t.Views().DirDiff().Lines(
			Contains("▼ /"),
			Contains("M a.txt"),
			Contains("A later.txt"),
			Contains("M link"),
			Contains("A new.txt").IsSelected(),
		)

		t.Views().DirDiff().FilterOrSearch("nothing")
		t.Views().DirDiff().Content(Contains("No matching files")).PressEscape()
		t.Views().DirDiff().FilterOrSearch("later")
		t.Views().DirDiff().Lines(Contains("A later.txt")).PressEscape()
		t.Views().DirDiff().IsFocused().Content(Contains("a.txt"))
		pressEditPath(t, t.Views().DirDiff(), "w", "g")
		t.ExpectPopup().Prompt().Title(Equals("Filter files by pattern:")).Type("new*").Confirm()
		t.Views().DirDiff().Lines(Contains("A new.txt")).PressEscape()
		t.Views().DirDiff().IsFocused().Content(Contains("a.txt"))

		// Leaving is confirmed, and Cancel stays.
		t.Views().DirDiff().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of left with right.")).Cancel()
		t.Views().DirDiff().IsFocused().Content(Contains("a.txt")).PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of left with right.")).Confirm()
		t.Views().Status().IsFocused().IsVisible()
		t.Views().Files().IsVisible()
		t.Views().DirDiff().IsInvisible()
	},
})

// compareDirectories opens the comparison of two directories named relative to the start
// directory.
func compareDirectories(t *TestDriver, left string, right string) {
	openDirectoryPrompts(t)
	t.ExpectPopup().Prompt().Title(Equals("Left directory path:")).Type(left).Confirm()
	absolute, _ := filepath.Abs(".")
	t.ExpectPopup().Prompt().Title(Equals("Right directory path:")).
		InitialText(Equals(absolute + string(filepath.Separator))).
		Clear().
		Type(right).
		Confirm()
}

// openDirectoryPrompts presses n d in Status.
func openDirectoryPrompts(t *TestDriver) {
	t.Views().Status().Focus().Press(config.Keybinding{"n"})
	t.ExpectPopup().Menu().Title(Equals("n"))
	t.Views().Menu().Press(config.Keybinding{"d"})
	t.ExpectPopup().Prompt().Title(Equals("Left directory path:"))
}

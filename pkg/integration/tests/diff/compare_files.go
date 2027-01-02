package diff

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n f compares two files of a repository in a workspace of their own: both sides are edited and saved, Escape goes to the reviewed diff where x takes a line and a selection is copied, a click picks the side, background refreshes and custom commands leave it alone, and leaving asks about unsaved sides before Status has its panes again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		setupCompareFilesConfig(cfg)
		cfg.GetUserConfig().CustomCommands = []config.CustomCommand{
			{Key: config.Keybinding{"<c-t>"}, Context: "global", Command: "touch custom_ran"},
		}
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("left.txt", notesWith("left five", "line 15"))
		shell.CreateFileAndAdd("right.txt", notesWith("right five", "line 15"))
		shell.Commit("first")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		compareFiles(t, "left.txt", "right.txt")

		t.Views().DiffEditor().IsFocused().
			Title(Equals("left.txt ↔ right.txt")).
			Content(Contains("left five").Contains("right five"))
		t.Views().Files().IsInvisible()
		t.Views().Status().IsInvisible()

		// The right file is edited first, and a click in the left column goes to the left one.
		t.Views().DiffEditor().Press(config.Keybinding{"R"})
		t.Views().DiffEditor().Title(Equals("left.txt ↔ right.txt*"))
		t.Views().DiffEditor().Click(3, 0)
		t.Views().DiffEditor().Subtitle(Contains("editing left.txt"))
		t.Views().DiffEditor().Press(config.Keybinding{"L"})
		// A background refresh changes nothing here: not the unsaved text, not the focus.
		t.RefreshInBackground()
		t.Views().DiffEditor().IsFocused().
			Title(Equals("left.txt* ↔ right.txt*")).
			Content(Contains("Lline 1").Contains("Rline 1"))
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("left.txt", Equals("L"+notesWith("left five", "line 15")))
		t.FileSystem().FileContent("right.txt", Equals(notesWith("right five", "line 15")))
		t.Views().DiffEditor().Press(config.Keybinding{"<f6>"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.FileSystem().FileContent("right.txt", Equals("R"+notesWith("right five", "line 15")))
		t.Views().DiffEditor().Title(Equals("left.txt ↔ right.txt"))

		// Escape goes to the reviewed diff, still alone, and Enter back into the editor.
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused()
		t.Views().Files().IsInvisible()
		t.Views().Main().PressEnter()
		t.Views().DiffEditor().IsFocused().PressEscape()

		// The layout keys work, and the inline one shows each side's line on a row of its own.
		t.Views().Main().IsFocused().Press(config.Keybinding{"\\"})
		t.ExpectToast(Contains("Diff layout"))
		t.Views().Main().Press(config.Keybinding{"\\"})
		t.ExpectToast(Contains("Diff layout"))
		t.Views().Main().NavigateToLine(Contains("+ Rline 1"))
		pressEditPath(t, t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.ExpectClipboard(Equals("Rline 1\n"))

		// F5 reads both files again.
		t.Shell().UpdateFile("left.txt", notesWith("changed outside", "line 15"))
		t.RefreshInBackground()
		t.Views().Main().IsFocused().Content(DoesNotContain("changed outside"))
		t.Views().Files().IsInvisible()
		t.Views().Main().Press(config.Keybinding{"<c-t>"})
		t.FileSystem().PathNotPresent("custom_ran")
		t.Views().Main().Press(config.Keybinding{"<f5>"})
		t.Views().Main().Content(Contains("changed outside"))

		// x takes the other side's line into the right file.
		t.Views().Main().NavigateToLine(Contains("- changed outside"))
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Title(Equals("left.txt ↔ right.txt*"))

		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to right.txt?")).
			Select(Contains("Keep editing")).
			Confirm()
		t.Views().Main().IsFocused().Title(Equals("left.txt ↔ right.txt*"))
		t.Views().Files().IsInvisible()

		t.Views().Main().PressEscape()
		t.ExpectPopup().Menu().
			Title(Equals("Unsaved changes")).
			Content(Contains("Save the changes to right.txt?")).
			Select(Contains("Discard")).
			Confirm()
		t.Views().Status().IsFocused().IsVisible()
		t.Views().Files().IsVisible()
		t.FileSystem().FileContent("right.txt", Equals("R"+notesWith("right five", "line 15")))

		// The repository's keys work again, the custom command's too.
		t.Views().Files().Focus().Press(config.Keybinding{"<c-t>"})
		t.FileSystem().PathPresent("custom_ran")
	},
})

// The scenarios of n f, which compares two files.

func setupCompareFilesConfig(cfg *config.AppConfig) {
	setupBuiltinEditConfig(cfg)
	cfg.GetUserConfig().Git.Log.ShowGraph = "never"
}

// openFilePrompts presses n f in Status.
func openFilePrompts(t *TestDriver) {
	t.Views().Status().Focus().Press(config.Keybinding{"n"})
	t.ExpectPopup().Menu().Title(Equals("n"))
	t.Views().Menu().Press(config.Keybinding{"f"})
	t.ExpectPopup().Prompt().Title(Equals("Left file path:"))
}

// compareFiles opens the comparison of two files named relative to the start directory.
func compareFiles(t *TestDriver, left string, right string) {
	openFilePrompts(t)
	t.ExpectPopup().Prompt().Title(Equals("Left file path:")).Type(left).Confirm()
	absolute, _ := filepath.Abs(".")
	t.ExpectPopup().Prompt().Title(Equals("Right file path:")).
		InitialText(Equals(absolute + string(filepath.Separator))).
		Clear().
		Type(right).
		Confirm()
}

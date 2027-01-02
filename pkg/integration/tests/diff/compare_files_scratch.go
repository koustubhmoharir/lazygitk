package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesScratch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n s opens two empty sides to type into: the difference is reviewed and taken with x, saving asks for a file name, refuses paths that can't be saved to and the other side's file, confirms before it overwrites, and each side then belongs to its file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCompareFilesConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("existing.txt", "existing\n")
		shell.Commit("first")
		shell.CreateDir("folder")
		shell.RunShellCommand("ln -s nowhere dangling.txt")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openScratch(t)
		t.Views().Files().IsInvisible()
		t.Views().Status().IsInvisible()
		t.Views().DiffEditor().Subtitle(DoesNotContain("Unsaved").DoesNotContain("delete"))

		// Nothing to save: no name is asked for. Text that is removed again leaves nothing unsaved.
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.Views().DiffEditor().IsFocused()
		typeInEditor(t, "z")
		t.Views().DiffEditor().Title(Equals("Untitled left ↔ Untitled right*"))
		t.Views().DiffEditor().Press(config.Keybinding{"<backspace>"})
		t.Views().DiffEditor().Title(Equals("Untitled left ↔ Untitled right"))

		// Two empty sides have no differences.
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().Content(Contains("There are no differences"))
		t.Views().Main().PressEnter()

		typeInEditor(t, "new")
		t.Views().DiffEditor().Press(config.Keybinding{"<f6>"})
		typeInEditor(t, "old")
		t.Views().DiffEditor().
			Title(Equals("Untitled left* ↔ Untitled right*")).
			Content(Contains("old").Contains("new"))

		// F5 leaves the typed text alone, and x takes the other side's line.
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().Press(config.Keybinding{"<f5>"})
		t.Views().Main().Content(Contains("old").Contains("new"))
		t.Views().Main().Press(config.Keybinding{"\\"})
		t.ExpectToast(Contains("Diff layout"))
		t.Views().Main().Press(config.Keybinding{"\\"})
		t.ExpectToast(Contains("Diff layout"))
		t.Views().Main().NavigateToLine(Contains("- old"))
		pressEditPath(t, t.Views().Main(), "y", "d")
		t.ExpectToast(Equals("Selected diff lines copied to clipboard"))
		t.ExpectClipboard(Equals("old\n"))
		// The left side is active: it loses its line, and is empty and so unmodified again.
		t.Views().Main().Press(config.Keybinding{"x"})
		t.Views().Main().Title(Equals("Untitled left ↔ Untitled right*")).Content(DoesNotContain("old"))
		pressEditPath(t, t.Views().Main(), "z", "u")
		t.Views().Main().Title(Equals("Untitled left* ↔ Untitled right*")).Content(Contains("- old"))
		t.Views().Main().PressEnter()

		// The paths that can't be saved to keep the prompt open with its text. The left side is
		// active here or is switched to.
		t.Views().DiffEditor().IsFocused().Click(3, 0)
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		prompt := func() *PromptDriver {
			return t.ExpectPopup().Prompt().Title(Equals("Save Untitled left as"))
		}
		prompt().Type("missing/left.txt").Confirm()
		t.ExpectToast(Contains("No such directory"))
		prompt().InitialText(Equals("missing/left.txt")).Clear().Type("missing/").Confirm()
		t.ExpectToast(Contains("No such directory"))
		prompt().Clear().Type("folder").Confirm()
		t.ExpectToast(Contains("That is a directory"))
		prompt().Clear().Type("dangling.txt").Confirm()
		t.ExpectToast(Contains("Not a regular file"))

		// An existing file is overwritten only once that is confirmed.
		prompt().Clear().Type("existing.t")
		t.Views().Prompt().PressTab()
		t.Views().Prompt().Content(Equals("existing.txt"))
		prompt().Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Overwrite the file?")).
			Content(Contains("existing.txt already exists")).
			Cancel()
		t.FileSystem().FileContent("existing.txt", Equals("existing\n"))
		prompt().InitialText(Equals("existing.txt")).Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Overwrite the file?")).
			Content(Contains("existing.txt already exists")).
			Confirm()
		t.Views().DiffEditor().IsFocused().Title(Equals("existing.txt ↔ Untitled right*"))
		t.FileSystem().FileContent("existing.txt", Equals("old"))

		// The history survives the save.
		t.Views().DiffEditor().Press(config.Keybinding{"<c-z>"})
		t.Views().DiffEditor().Title(Equals("existing.txt* ↔ Untitled right*"))
		t.Views().DiffEditor().Press(config.Keybinding{"<c-y>"})
		t.Views().DiffEditor().Title(Equals("existing.txt ↔ Untitled right*"))

		// The other side can't have the same file, also through a link.
		t.Shell().RunShellCommand("ln -s existing.txt link.txt")
		t.Views().DiffEditor().Press(config.Keybinding{"<f6>"})
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		right := func() *PromptDriver {
			return t.ExpectPopup().Prompt().Title(Equals("Save Untitled right as"))
		}
		right().Type("link.txt").Confirm()
		t.ExpectToast(Contains("That is the file of the other side"))
		right().Clear().Type("folder/right.txt").Confirm()
		t.Views().DiffEditor().IsFocused().Title(Equals("existing.txt ↔ right.txt"))
		t.FileSystem().FileContent("folder/right.txt", Equals("new"))
		t.Shell().RunShellCommand("test ! -x folder/right.txt")

		// Both are files now: later saves write them, and F5 reads them again.
		typeInEditor(t, "er")
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.Views().DiffEditor().Title(Equals("existing.txt ↔ right.txt"))
		t.FileSystem().FileContent("folder/right.txt", Contains("er"))
		t.Shell().UpdateFile("existing.txt", "outside\n")
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().Press(config.Keybinding{"<f5>"})
		t.Views().Main().Content(Contains("outside"))
		t.Views().Main().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of existing.txt with right.txt.")).Confirm()
		t.Views().Status().IsFocused()
	},
})

// openScratch presses n s in Status, which opens the editor on two empty sides.
func openScratch(t *TestDriver) {
	t.Views().Status().Focus().Press(config.Keybinding{"n"})
	t.ExpectPopup().Menu().Title(Equals("n"))
	t.Views().Menu().Press(config.Keybinding{"s"})
	t.Views().DiffEditor().IsFocused().Title(Equals("Untitled left ↔ Untitled right"))
}

// typeInEditor types text, which has no spaces, into the diff editor.
func typeInEditor(t *TestDriver, text string) {
	for _, r := range text {
		t.Views().DiffEditor().Press(config.Keybinding{string(r)})
	}
}

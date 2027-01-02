package diff

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesErrors = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n f keeps a prompt open with its text for a path that can't be compared and goes back to the first prompt on Escape; a file changed on disk is not overwritten unasked; binary files are shown as git's diff; equal files open and say so",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupCompareFilesConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFile("one.txt", "one\n")
		shell.CreateFile("two.txt", "two\n")
		shell.CreateFile("same.txt", "one\n")
		shell.CreateFile("one.bin", "one\x00\n")
		shell.CreateFile("two.bin", "two\x00\n")
		shell.CreateDir("folder")
		shell.RunShellCommand("ln -s one.txt link.txt")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		absolute, _ := filepath.Abs(".")
		prefix := absolute + string(filepath.Separator)

		openFilePrompts(t)
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).Type("nope").Confirm()
		t.ExpectToast(Contains("No such file"))
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).InitialText(Equals("nope")).Clear().Type("folder").Confirm()
		t.ExpectToast(Contains("Not a regular file"))
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).InitialText(Equals("folder")).Clear().Type("one.t")
		// Tab completes a file's name, with no separator.
		t.Views().Prompt().PressTab()
		t.Views().Prompt().Content(Equals("one.txt"))
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).Confirm()

		t.ExpectPopup().Prompt().Title(Equals("Right file path:")).Type("link.txt").Confirm()
		t.ExpectToast(Contains("That is the left file"))
		// Escape goes back to the left prompt with its text, and Escape there cancels.
		t.ExpectPopup().Prompt().Title(Equals("Right file path:")).InitialText(Equals(prefix + "link.txt")).Cancel()
		t.ExpectPopup().Prompt().Title(Equals("Left file path:")).InitialText(Equals("one.txt")).Cancel()
		t.Views().Status().IsFocused()

		// A file changed on disk is asked about before it is written.
		compareFiles(t, "one.txt", "two.txt")
		t.Views().DiffEditor().IsFocused().Press(config.Keybinding{"X"})
		t.Shell().UpdateFile("two.txt", "elsewhere\n")
		t.Views().DiffEditor().Press(config.Keybinding{"<c-s>"})
		t.ExpectPopup().Menu().Title(Equals("File changed")).Content(Contains("two.txt has changed since you started editing.")).Select(Contains("Reload")).Confirm()
		t.Views().DiffEditor().IsFocused().Content(Contains("elsewhere").DoesNotContain("Xtwo"))
		t.FileSystem().FileContent("two.txt", Equals("elsewhere\n"))
		t.Views().DiffEditor().PressEscape()
		t.Views().Main().IsFocused().PressEscape()
		// Leaving is confirmed, and a second Escape cancels the question.
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of one.txt with two.txt.")).Cancel()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of one.txt with two.txt.")).Confirm()
		t.Views().Status().IsFocused()

		compareFiles(t, "one.bin", "two.bin")
		t.Views().Main().IsFocused().Content(Contains("Binary files"))
		t.Views().Main().PressEnter()
		t.ExpectToast(Contains("can't be edited"))
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of one.bin with two.bin.")).Confirm()
		t.Views().Status().IsFocused()

		compareFiles(t, "one.txt", "same.txt")
		t.Views().DiffEditor().IsFocused().Content(Contains("one")).PressEscape()
		t.Views().Main().IsFocused().Content(Contains("The two files have the same content"))
		t.Views().Main().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of one.txt with same.txt.")).Confirm()
		t.Views().Status().IsFocused()
	},
})

package diff

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CompareFilesDirectoriesWithoutRepository = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "n d compares two directories from the empty workspace: a bad path keeps its prompt, ignored files are left out, a file is edited and saved with no repository, equal directories say so, quitting asks about unsaved edits, and leaving goes back to the empty workspace",
	ExtraCmdArgs: []string{},
	// Test directories are inside lazygitk's own checkout, which git must not find.
	ExtraEnvVars: map[string]string{"GIT_CEILING_DIRECTORIES": "{{actualPath}}"},
	Skip:         false,
	SetupConfig: func(cfg *config.AppConfig) {
		setupCompareFilesConfig(cfg)
		cfg.GetUserConfig().NotARepository = "skip"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("../plain")
		shell.Chdir("../plain")
		shell.CreateFile("one/.gitignore", "*.log\n")
		shell.CreateFile("two/.gitignore", "*.log\n")
		shell.CreateFile("one/skipped.log", "one\n")
		shell.CreateFile("two/skipped.log", "two\n")
		shell.CreateFile("one/file.txt", "one\n")
		shell.CreateFile("two/file.txt", "two\n")
		shell.CreateFile("copy/file.txt", "one\n")
		shell.CreateFile("copy/.gitignore", "*.log\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		absolute, _ := filepath.Abs("../plain")
		prefix := absolute + string(filepath.Separator)
		t.Views().Main().Content(Contains("Compare two directories"))

		openDirectoryPrompts(t)
		t.ExpectPopup().Prompt().Title(Equals("Left directory path:")).Type("nope").Confirm()
		t.ExpectToast(Contains("No such directory"))
		t.ExpectPopup().Prompt().Title(Equals("Left directory path:")).InitialText(Equals("nope")).Clear().Type("one/file.txt").Confirm()
		t.ExpectToast(Contains("Not a directory"))
		t.ExpectPopup().Prompt().Title(Equals("Left directory path:")).InitialText(Equals("one/file.txt")).Clear().Type("on")
		// Tab completes directories.
		t.Views().Prompt().PressTab()
		t.Views().Prompt().Content(Equals("one/"))
		t.ExpectPopup().Prompt().Title(Equals("Left directory path:")).Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Right directory path:")).InitialText(Equals(prefix)).Clear().Type("one").Confirm()
		t.ExpectToast(Contains("That is the left directory. Choose another."))
		t.ExpectPopup().Prompt().Title(Equals("Right directory path:")).InitialText(Equals("one")).Cancel()
		t.ExpectPopup().Prompt().Title(Equals("Left directory path:")).InitialText(Equals("one/")).Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Right directory path:")).Clear().Type("two").Confirm()

		t.Views().DirDiff().IsFocused().
			Title(Equals("one ↔ two")).
			Lines(Contains("M file.txt")).
			PressEnter()
		t.Views().Main().IsFocused().PressEnter()
		t.Views().DiffEditor().IsFocused().
			Press(config.Keybinding{"X"}).
			Press(config.Keybinding{"<c-s>"}).
			Press(config.Keybinding{"Y"}).
			PressEscape()
		t.FileSystem().FileContent("../plain/two/file.txt", Equals("Xtwo\n"))

		t.Views().Main().IsFocused().Press(config.Keybinding{"q"})
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Content(Contains("Save the changes to two/file.txt?")).
			Select(Contains("Keep editing")).Confirm()
		t.Views().Main().IsFocused().PressEscape()
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Content(Contains("Save the changes to two/file.txt?")).
			Select(Contains("→ Save")).Confirm()
		// The edit was asked about on the way to the list, so leaving asks only to be confirmed.
		t.Views().DirDiff().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of one with two.")).Confirm()
		t.Views().Status().IsFocused().IsVisible()
		t.Views().Main().Content(Contains("Compare two directories").DoesNotContain("Xtwo"))
		t.FileSystem().FileContent("../plain/two/file.txt", Equals("XYtwo\n"))

		openDirectoryPrompts(t)
		t.ExpectPopup().Prompt().Title(Equals("Left directory path:")).Type("one").Confirm()
		t.ExpectPopup().Prompt().Title(Equals("Right directory path:")).Clear().Type("copy").Confirm()
		t.Views().DirDiff().IsFocused().Content(Contains("No differences"))
		t.Views().Main().Content(Contains("No differences"))
		t.Views().DirDiff().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Leave the comparison?")).Content(Equals("This closes the comparison of one with copy.")).Confirm()
		t.Views().Status().IsFocused()
	},
})

package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AllFilesStage = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Stage an ignored file from All files with Space after a question that names its rule; Git then tracks it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(".gitignore", "build/\n*.log\n").
			CreateFileAndAdd("tracked.txt", "one").
			Commit("first").
			UpdateFile("tracked.txt", "changed")
		shell.CreateFile("debug.log", "log")
		shell.CreateFile("new.txt", "new")
		shell.CreateFile("src/a.txt", "a")
		shell.CreateFile("src/b.log", "b")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("tracked.txt"))
		t.GlobalPress(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})

		// Space on an ignored file asks first; the question names the rule and its line.
		t.Views().AllFiles().
			IsFocused().
			NavigateToLine(Contains("debug.log")).
			Press(config.Keybinding{"<space>"}).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Stage an ignored file")).
					Content(Equals("debug.log is ignored by *.log in .gitignore, line 2. Stage it anyway? Git then tracks it.")).
					Confirm()
			})

		// Git tracks the file now, and Files shows it as added.
		t.Views().AllFiles().
			ContainsLines(
				Contains("A  debug.log"),
			)
		t.Views().Files().
			ContainsLines(
				Contains("A  debug.log"),
			)

		// With a filter on, a folder is staged without the ignored files in it.
		t.GlobalPress(config.Keybinding{"w"})
		t.Views().Menu().Press(config.Keybinding{"g"})
		t.ExpectPopup().Prompt().Title(Equals("Filter files by pattern:")).Type("src/**").Confirm()
		t.Views().AllFiles().
			NavigateToLine(Contains("src")).
			Press(config.Keybinding{"<right>"}).
			Press(config.Keybinding{"x"})
		t.ExpectToast(Equals("Disabled: A filter hides files of this directory. Clear it to delete the directory's ignored files."))
		t.Views().AllFiles().
			Press(config.Keybinding{"<space>"}).
			Content(Contains("A  a.txt").Contains("!! b.log")).
			PressEscape().
			IsFocused()

		// Space on a file that is not ignored stages it, as in Files, without a question.
		t.Views().AllFiles().
			NavigateToLine(Contains("new.txt")).
			Press(config.Keybinding{"<space>"})
		t.Views().Files().
			ContainsLines(
				Contains("A  new.txt"),
			)
	},
})

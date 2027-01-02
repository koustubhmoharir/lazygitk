package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ExplainIgnore = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v i says which rule ignores a file, in Files and in All files; a tracked file matched by a rule is explained; a file no rule ignores says so",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		shared.UseDefaultKeymap(config)
		config.GetUserConfig().OS.EditAtLine = "echo {{filename}}:{{line}} > edit-command"
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(".gitignore", "build/\n*.log\n").
			CreateFileAndAdd("tracked.txt", "one").
			CreateFile("kept.log", "kept").
			RunCommand([]string{"git", "add", "-f", "kept.log"}).
			Commit("first").
			UpdateFile("tracked.txt", "changed").
			UpdateFile("kept.log", "changed")
		shell.CreateFile("debug.log", "log")
		shell.CreateFile("build/out.o", "object")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// v opens the inspect menu of the focused view; i in it asks why the file is ignored.
		explain := func(view *ViewDriver) {
			view.Press(config.Keybinding{"v"})
			t.Views().Menu().Press(config.Keybinding{"i"})
		}

		// In Files, a tracked file that a rule matches says the rule has no effect, and the rule can be opened.
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("kept.log"))
		explain(t.Views().Files())
		t.ExpectPopup().Menu().
			Title(Equals("kept.log")).
			Content(Contains("*.log in .gitignore, line 2, matches it, but the file is tracked, so the rule has no")).
			Select(Contains("Open the rule")).
			Confirm()
		t.FileSystem().FileContent("edit-command", Contains(".gitignore:2\n"))

		// On a file that no rule ignores, the menu says so and offers nothing.
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("tracked.txt"))
		explain(t.Views().Files())
		t.ExpectPopup().Menu().
			Title(Equals("tracked.txt")).
			Content(Contains("No rule ignores it."))
		t.ExpectPopup().Menu().Title(Equals("tracked.txt")).Cancel()

		// In All files, an ignored file names its rule, and a file in an ignored directory names the directory's rule.
		t.Views().Files().
			IsFocused()
		t.GlobalPress(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})
		t.Views().AllFiles().
			IsFocused().
			NavigateToLine(Contains("debug.log"))
		explain(t.Views().AllFiles())
		t.ExpectPopup().Menu().
			Title(Equals("debug.log")).
			Content(Contains("*.log in .gitignore, line 2, ignores it."))
		t.ExpectPopup().Menu().Title(Equals("debug.log")).Cancel()

		t.Views().AllFiles().
			IsFocused().
			NavigateToLine(Contains("▶ build")).
			Press(config.Keybinding{"<right>"}).
			NavigateToLine(Contains("out.o"))
		explain(t.Views().AllFiles())
		t.ExpectPopup().Menu().
			Title(Equals("build/out.o")).
			Content(Contains("build/ in .gitignore, line 1, ignores the directory build")).
			Content(Contains("and with it everything")).
			Content(Contains("inside. A rule for the file alone can't undo that."))
		t.ExpectPopup().Menu().Title(Equals("build/out.o")).Cancel()
	},
})

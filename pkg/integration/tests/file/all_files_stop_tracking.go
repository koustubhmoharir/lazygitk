package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AllFilesStopTracking = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The i menu in All files: Stop tracking a file without changes, and Ignore and Exclude are disabled for an ignored file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(".gitignore", "*.log\n").
			CreateFileAndAdd("config.local", "secret\n").
			Commit("add config")
		shell.CreateFile("debug.log", "log")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused()
		t.GlobalPress(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})

		// An ignored file already has its rule, so Ignore and Exclude are disabled.
		t.Views().AllFiles().
			IsFocused().
			NavigateToLine(Contains("debug.log")).
			Press(config.Keybinding{"i"})
		t.ExpectPopup().Menu().
			Title(Equals("Ignore or exclude file")).
			Select(Contains("Add to .gitignore")).
			Tooltip(Equals("Disabled: It is already ignored."))
		t.ExpectPopup().Menu().Title(Equals("Ignore or exclude file")).Cancel()

		// The same menu as Files has, with Stop tracking for a tracked file.
		t.Views().AllFiles().
			NavigateToLine(Contains("config.local")).
			Press(config.Keybinding{"i"})
		t.ExpectPopup().Menu().
			Title(Equals("Ignore or exclude file")).
			Select(Contains("Stop tracking")).
			Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Stop tracking")).
			Content(Equals("Stop tracking config.local? It stays on your disk, but anyone who pulls the commit loses their copy.")).
			Confirm()

		// The file stays on disk. Its removal from the index is staged.
		t.FileSystem().FileContent("config.local", Equals("secret\n"))
		t.Views().Files().
			ContainsLines(
				Contains("D  config.local"),
			)
	},
})

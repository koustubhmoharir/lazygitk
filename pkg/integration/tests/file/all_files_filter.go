package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AllFilesFilter = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Filter the All files list to its tracked, untracked or ignored files with w s",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(".gitignore", "*.log\n").
			CreateFileAndAdd("tracked.txt", "one").
			Commit("first")
		shell.CreateFile("new.txt", "new")
		shell.CreateFile("debug.log", "log")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused()
		t.GlobalPress(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})

		t.Views().AllFiles().
			IsFocused().
			Lines(
				Contains("▼ /"),
				Contains(".gitignore"),
				Contains("!! debug.log"),
				Contains("?? new.txt"),
				Contains("tracked.txt"),
			)
		t.GlobalPress(config.Keybinding{"w"})
		t.Views().Menu().Press(config.Keybinding{"s"})

		t.ExpectPopup().Menu().
			Title(Equals("Show which files?")).
			Select(Contains("Show only ignored files")).
			Confirm()

		t.Views().AllFiles().
			Subtitle(Equals("(only ignored)")).
			Lines(
				Equals("!! debug.log"),
			)

		t.GlobalPress(config.Keybinding{"w"})
		t.Views().Menu().Press(config.Keybinding{"s"})

		t.ExpectPopup().Menu().
			Title(Equals("Show which files?")).
			Select(Contains("Show only tracked files")).
			Confirm()

		t.Views().AllFiles().
			Subtitle(Equals("(only tracked)")).
			Lines(
				Contains("▼ /"),
				Contains(".gitignore"),
				Contains("tracked.txt"),
			)
	},
})

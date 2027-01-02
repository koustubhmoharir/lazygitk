package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AllFilesRefresh = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The All files list is read again when the repository is refreshed, and keeps its open directories",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(".gitignore", "build/\n").
			CreateFileAndAdd("tracked.txt", "one").
			Commit("first")
		shell.CreateFile("build/out.o", "object")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused()
		t.GlobalPress(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})

		t.Views().AllFiles().
			IsFocused().
			NavigateToLine(Contains("▶ build")).
			PressEnter().
			Lines(
				Contains("▼ /"),
				Contains(".gitignore"),
				Contains("!! ▼ build"),
				Contains("!! out.o"),
				Contains("tracked.txt"),
			)

		t.Shell().CreateFile("later.txt", "later")
		t.GlobalPress(config.Keybinding{"<f5>"})

		t.Views().AllFiles().
			IsFocused().
			Lines(
				Contains("▼ /"),
				Contains(".gitignore"),
				Contains("!! ▼ build"),
				Contains("!! out.o"),
				Contains("?? later.txt"),
				Contains("tracked.txt"),
			)

		// Once a file in the folder is tracked, the folder isn't ignored any more, only its other files.
		t.Shell().CreateFile("build/kept.txt", "kept").RunCommand([]string{"git", "add", "-f", "build/kept.txt"})
		t.GlobalPress(config.Keybinding{"<f5>"})

		t.Views().AllFiles().
			IsFocused().
			Lines(
				Contains("▼ /"),
				Contains(".gitignore"),
				Equals("  ▼ build"),
				Contains("A  kept.txt"),
				Contains("!! out.o"),
				Contains("?? later.txt"),
				Contains("tracked.txt"),
			)
	},
})

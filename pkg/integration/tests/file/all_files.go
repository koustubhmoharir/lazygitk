package file

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var AllFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Show every file of the working tree with v f in Files: status codes, opening an ignored directory, content and the rule of an ignored file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd(".gitignore", "build/\n*.log\n").
			CreateFileAndAdd("tracked.txt", "one").
			Commit("first")
		shell.UpdateFile("tracked.txt", "changed")
		shell.CreateFile("new.txt", "new")
		shell.CreateFile("build/out.o", "object")
		shell.CreateFile("debug.log", "log")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("tracked.txt"))
		t.GlobalPress(config.Keybinding{"v"})
		t.Views().Menu().Press(config.Keybinding{"f"})

		t.Views().AllFiles().
			IsFocused().
			Title(Equals("All files")).
			Lines(
				Contains("▼ /"),
				Contains(".gitignore"),
				Contains("!! ▶ build"),
				Contains("!! debug.log"),
				Contains("?? new.txt"),
				Contains("M tracked.txt"),
			).
			NavigateToLine(Contains("▼ /")).
			Tap(func() {
				t.Views().Main().ContainsLines(
					Equals("Directory: .  (5 entries)"),
					Equals(""),
					Equals("!! build/"),
					Equals("   .gitignore"),
				)
			}).
			// Opening the ignored folder reads its files.
			NavigateToLine(Contains("▶ build")).
			Tap(func() {
				t.Views().Main().
					Content(Contains("Directory: build  (1 entry)").Contains("!! out.o")).
					Subtitle(Equals("Ignored by build/ in .gitignore, line 1"))
			}).
			PressEnter().
			Lines(
				Contains("▼ /"),
				Contains(".gitignore"),
				Contains("!! ▼ build"),
				Contains("!! out.o"),
				Contains("!! debug.log"),
				Contains("?? new.txt"),
				Contains("M tracked.txt"),
			).
			// Its file shows its content, and the rule that ignores it.
			NavigateToLine(Contains("out.o")).
			Tap(func() {
				t.Views().Main().
					Title(Equals("Content")).
					Content(Contains("object")).
					Subtitle(Equals("Ignored by build/ in .gitignore, line 1"))
			}).
			// Escape returns to Files, with the same file selected.
			NavigateToLine(Contains("tracked.txt")).
			PressEscape()

		t.Views().Files().
			IsFocused().
			SelectedLine(Contains("tracked.txt"))
	},
})

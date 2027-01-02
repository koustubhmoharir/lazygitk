package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var GlobFilterFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Filter working files by glob and stage only visible files in a directory",
	SetupConfig: setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.CreateFileAndAdd("src/main.go", "before\n")
		shell.CreateFileAndAdd("src/main_test.go", "before\n")
		shell.CreateFileAndAdd("src/readme.txt", "before\n")
		shell.Commit("initial")
		shell.UpdateFile("src/main.go", "after\n")
		shell.UpdateFile("src/main_test.go", "after\n")
		shell.UpdateFile("src/readme.txt", "after\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().Focus().Press(config.Keybinding{"w"})
		t.GlobalPress(config.Keybinding{"g"})
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("*.go !*_test.go")
		t.Views().Files().Content(Contains("main.go")).Content(DoesNotContain("main_test.go")).Content(DoesNotContain("readme.txt"))
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Confirm()
		t.Views().Files().Title(Contains("1/3 *.go !*_test.go"))
		pressEditPath(t, t.Views().Files(), "w", "g")
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).InitialText(Equals("*.go !*_test.go")).Clear().Type("*.txt")
		t.Views().Files().Content(Contains("readme.txt")).Content(DoesNotContain("main.go"))
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type(" [").Confirm()
		t.Views().Prompt().IsFocused().Subtitle(Contains("a character class is not closed"))
		t.Views().Files().Content(Contains("readme.txt")).Content(DoesNotContain("main.go"))
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Cancel()
		t.Views().Files().Content(Contains("main.go")).Content(DoesNotContain("readme.txt"))
		t.Views().Files().NavigateToLine(Contains("src")).Press(config.Keybinding{"<space>"})
		dumpToFile(t, "git diff --cached --name-only", ".git/staged-files")
		dumpToFile(t, "git diff --name-only", ".git/unstaged-files")
		t.FileSystem().FileContent(".git/staged-files", Equals("src/main.go\n"))
		t.FileSystem().FileContent(".git/unstaged-files", Equals("src/main_test.go\nsrc/readme.txt\n"))
		t.Views().Files().PressEscape().Content(Contains("main_test.go")).Content(Contains("readme.txt"))
		pressEditPath(t, t.Views().Files(), "w", "g")
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("*.missing").Confirm()
		t.Views().Files().Content(Contains("No matching files"))
		t.Views().Main().Content(Contains("No matching files"))
		pressEditPath(t, t.Views().Files(), "w", "g")
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Clear().Confirm()
		t.Views().Files().Content(Contains("main_test.go")).Content(Contains("readme.txt"))
	},
})

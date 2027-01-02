package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var GlobFilterCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Keep the commit file glob when changing commits and clear it with Escape",
	SetupConfig: setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("first.go", "first\n")
		shell.CreateFileAndAdd("first.txt", "first\n")
		shell.Commit("first")
		shell.CreateFileAndAdd("another.go", "another\n")
		shell.CreateFileAndAdd("second.go", "second\n")
		shell.CreateFileAndAdd("second.txt", "second\n")
		shell.Commit("second")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().NavigateToLine(Contains("second")).PressEnter()
		t.Views().CommitFiles().IsFocused().Press(config.Keybinding{"w"})
		t.GlobalPress(config.Keybinding{"g"})
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("*.go")
		t.Views().CommitFiles().Content(Contains("second.go")).Content(DoesNotContain("second.txt"))
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Confirm()
		t.Views().CommitFiles().Title(Contains("2/3 *.go")).FilterOrSearch("second").Content(DoesNotContain("another.go")).Content(DoesNotContain("second.txt"))
		t.Views().CommitFiles().PressEscape().Content(Contains("another.go")).Content(DoesNotContain("second.txt"))
		t.Views().Commits().Focus().NavigateToLine(Contains("first")).PressEnter()
		t.Views().CommitFiles().IsFocused().Content(Contains("first.go")).Content(DoesNotContain("first.txt"))
		t.Views().CommitFiles().PressEscape().Content(Contains("first.txt"))
		t.Views().CommitFiles().PressEscape()
		pressEditPath(t, t.Views().Commits().IsFocused().NavigateToLine(Contains("second")), "d", "p")
		pressEditPath(t, t.Views().CommitFiles().IsFocused(), "w", "g")
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("!*.go").Confirm()
		t.Views().CommitFiles().Title(Contains("1/3 !*.go")).Content(Contains("second.txt")).Content(DoesNotContain("second.go"))
		t.Views().CommitFiles().PressEscape().Content(Contains("second.go"))
	},
})

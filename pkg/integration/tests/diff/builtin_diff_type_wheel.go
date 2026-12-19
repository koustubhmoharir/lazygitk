package diff

import (
	"fmt"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinDiffTypeWheel = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The wheel scrolls the editor without moving its caret, and the next key brings the caret back into view",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		lines := make([]string, 300)
		for i := range lines {
			lines[i] = fmt.Sprintf("line %d", i+1)
		}
		shell.CreateFileAndAdd("long.txt", strings.Join(lines, "\n")+"\n")
		shell.Commit("first")
		lines[0] = "first changed"
		shell.UpdateFile("long.txt", strings.Join(lines, "\n")+"\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused().NavigateToLine(Contains("long.txt"))
		pressEditPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Contains("Diff renderer: built-in"))
		t.Views().Files().PressEnter()
		t.Views().Main().IsFocused().NavigateToLine(Contains("+ first changed"))
		t.Views().Main().Press(config.Keybinding{"<enter>"})
		t.Views().DiffEditor().IsFocused()

		// The wheel moves the view down and leaves the caret on the first line.
		t.Views().DiffEditor().ScrollWheelDown().ScrollWheelDown().ScrollWheelDown()
		t.Views().DiffEditor().OriginYAtLeast(1).Content(DoesNotContain("+ first changed"))

		// The next letter goes to the caret, on the first line, and the view shows the caret again.
		t.Views().DiffEditor().Press(config.Keybinding{"Q"})
		t.Views().DiffEditor().Content(Contains("Qfirst changed"))
	},
})

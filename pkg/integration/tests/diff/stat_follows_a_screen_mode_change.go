package diff

import (
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StatFollowsAScreenModeChange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A commit's diffstat is laid out again to the width the view has after a screen mode change narrows it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		// Enough added lines that git scales the graph to the width it has,
		// rather than drawing one mark per line.
		lines := make([]string, 200)
		for i := range lines {
			lines[i] = "line " + strconv.Itoa(i)
		}
		shell.CreateFileAndAdd("file1", strings.Join(lines, "\n")+"\n")
		shell.Commit("add file1")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("add file1").IsSelected(),
			)

		t.Views().Main().
			Content(MatchesRegexp(`(?m)^A file1  \+200 -0 \+{80,}$`)).
			Content(Contains("1 file changed +200 -0"))

		// The focused panel takes half the screen, which leaves the main view
		// narrower than it was.
		t.Views().Commits().Press(keys.Universal.NextScreenMode)

		// The bar is drawn again to the narrower width, which is still wide enough to show it.
		t.Views().Main().
			Content(MatchesRegexp(`(?m)^A file1  \+200 -0 \+{20,79}$`)).
			Content(Contains("1 file changed +200 -0"))
	},
})

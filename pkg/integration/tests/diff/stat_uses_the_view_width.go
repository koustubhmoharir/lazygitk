package diff

import (
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var StatUsesTheViewWidth = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The diffstat of a commit is laid out to the width of the view showing it",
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

		// The built-in commit view draws each file's bar from the view's width: a row of 200 added lines
		// fills it, rather than one mark per line.
		t.Views().Main().
			Content(MatchesRegexp(`(?m)^A file1  \+200 -0 \+{80,}$`))
	},
})

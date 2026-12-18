package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var DetailsFollowCursor = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The details pane shows the commit of the selected line, with its author and its diff of the file, and follows the cursor; a line not committed yet says so",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")

		t.Views().Blame().NavigateToLine(Contains("bob changed five"))
		t.Views().Secondary().
			Content(Contains("Author: Bob <bob@example.com>")).
			Content(Contains("bob changed five"))

		t.Views().Blame().NavigateToLine(Contains("line 20"))
		t.Views().Secondary().
			Content(Contains("Author: Ann <ann@example.com>")).
			Content(Contains("first"))

		t.Views().Blame().NavigateToLine(Contains("working fifteen"))
		t.Views().Secondary().
			Content(Contains("This line is not committed yet"))
	},
})

package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SearchMovesDetails = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A search in the blame selects its matches, and n and N move between them with the details pane following",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")

		// "fi" matches "five", on the line Bob changed, and "fifteen", on the line not committed yet.
		t.Views().Blame().FilterOrSearch("fi")
		t.Views().Search().Content(Contains("matches for 'fi' (1 of 2)"))
		t.Views().Blame().SelectedLine(Contains("bob changed five"))
		t.Views().Secondary().Content(Contains("Author: Bob <bob@example.com>"))

		t.Views().Blame().Press(keys.Universal.NextMatch)
		t.Views().Blame().SelectedLine(Contains("working fifteen"))
		t.Views().Secondary().Content(Contains("This line is not committed yet"))

		t.Views().Blame().Press(keys.Universal.PrevMatch)
		t.Views().Blame().SelectedLine(Contains("bob changed five"))
		t.Views().Secondary().Content(Contains("Author: Bob <bob@example.com>"))
	},
})

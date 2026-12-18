package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ClickSelectsLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A click on a line of the blame selects it, and the details pane shows its commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().SelectedLine(Contains("line 1"))
		t.Views().Secondary().Content(Contains("Author: Ann"))

		t.Views().Blame().
			Click(2, 4).
			IsFocused().
			SelectedLine(Contains("bob changed five"))
		t.Views().Secondary().Content(Contains("Author: Bob"))
	},
})

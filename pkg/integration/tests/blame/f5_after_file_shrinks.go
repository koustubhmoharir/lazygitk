package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var F5AfterFileShrinks = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "F5 after the working file became shorter draws the blame of the shorter file with the cursor on one of its lines",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("line 20"))

		t.Shell().UpdateFile("notes.txt", "alpha\nbeta\ngamma\n")
		t.Views().Blame().Press(config.Keybinding{"<f5>"})

		t.Views().Blame().
			Content(Contains("gamma")).
			Content(DoesNotContain("line 20")).
			SelectedLine(Contains("gamma"))
	},
})

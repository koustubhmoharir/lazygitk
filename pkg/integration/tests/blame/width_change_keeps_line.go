package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var WidthChangeKeepsLine = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A change of the blame view's width, as a screen mode change makes, draws the blame again with the line selected and the scroll kept",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("bob changed five"))

		t.Views().Blame().Press(keys.Universal.NextScreenMode)

		t.Views().Blame().
			IsFocused().
			Title(Contains("Blame: notes.txt (working file)")).
			SelectedLine(Contains("bob changed five")).
			Content(Contains("line 20"))
	},
})

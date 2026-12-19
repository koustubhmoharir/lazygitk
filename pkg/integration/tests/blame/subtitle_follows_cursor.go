package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var SubtitleFollowsCursor = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The subtitle follows the selected line’s commit",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")

		t.Views().Blame().NavigateToLine(Contains("bob changed five"))
		t.Views().Blame().Subtitle(Contains("second"))
		t.Views().Secondary().IsInvisible()
		t.Views().Blame().NavigateToLine(Contains("line 20"))
		t.Views().Blame().Subtitle(Contains("first"))
		t.Views().Blame().NavigateToLine(Contains("working fifteen"))
		t.Views().Blame().Subtitle(DoesNotContain("first"))
	},
})

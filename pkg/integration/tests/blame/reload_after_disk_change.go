package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ReloadAfterDiskChange = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "F5 in the blame of the working file draws it again from the file on disk, and keeps the selected line",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")
		t.Views().Blame().NavigateToLine(Contains("working fifteen"))

		t.Shell().UpdateFile("notes.txt", shared.BlameNotesWith("bob changed five", "edited on disk"))
		t.Views().Blame().Press(config.Keybinding{"<f5>"})

		t.Views().Blame().
			Content(Contains("edited on disk")).
			Content(DoesNotContain("working fifteen")).
			SelectedLine(Contains("edited on disk"))
	},
})

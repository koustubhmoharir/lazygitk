package blame

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var OpenFromFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "v b on a file in Files opens its blame: each line shows the commit that last changed it, and the title names the path and the working file",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo:    shared.SetupBlameHistory,
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		shared.OpenBlameOfFile(t, "notes.txt")

		t.Views().Blame().
			Title(Contains("Blame: notes.txt (working file)")).
			Content(Contains("bob changed five")).
			Content(Contains("Not committed yet"))
	},
})

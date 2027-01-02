package stash

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PopStagedNewFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pop a stash with a staged change and a staged new file, where only the change comes back unstaged",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CreateFile("file", "content")
		shell.GitAddAll()
		shell.Commit("add file")
		shell.UpdateFile("file", "changed content")
		shell.CreateFile("new-file", "new content")
		shell.GitAddAll()
		shell.Stash("stash one")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Stash().
			Focus().
			Press(config.Keybinding{"g"})
		t.ExpectPopup().Menu().Title(Equals("g"))
		t.Views().Menu().Press(config.Keybinding{"s"})
		t.ExpectPopup().Menu().Title(Equals("g s"))
		t.Views().Menu().Press(config.Keybinding{"p"})

		t.ExpectPopup().Confirmation().
			Title(Equals("Pop the stash?")).
			Content(Contains("Staged changes will come back unstaged, except for new files.")).
			Confirm()

		t.Views().Stash().IsEmpty()
		t.Views().Files().Lines(
			Equals("▼ /"),
			Equals("   M file"),
			Equals("  A  new-file"),
		)
	},
})

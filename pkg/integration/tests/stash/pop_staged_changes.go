package stash

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PopStagedChanges = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Pop a stash whose staged change comes back unstaged",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CreateFile("file", "content")
		shell.GitAddAll()
		shell.Commit("add file")
		shell.UpdateFile("file", "changed content")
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
			Content(Contains("The changes of stash@{0} On master: stash one will be added to your files, and the stash will be dropped. Staged changes will come back unstaged. If there are conflicts, the stash will be kept.")).
			Confirm()

		t.Views().Stash().IsEmpty()
		t.Views().Files().
			Lines(
				Contains("file"),
			)
	},
})

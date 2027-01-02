package stash

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ShowWithBranchNamedStash = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "View stash when there is a branch also named 'stash'",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CreateFile("file", "content")
		shell.GitAddAll()

		shell.NewBranch("stash")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Stash().
			IsEmpty()

		t.Views().Files().
			Lines(
				Contains("file"),
			).
			Press(keys.Files.StashAllChanges)

		t.ExpectPopup().Prompt().Title(Equals("Message for the stash (optional):")).Type("my stashed file").Confirm()

		t.Views().Stash().
			Lines(
				MatchesRegexp(`\ds .* my stashed file`),
			)

		t.Views().Files().
			IsEmpty()

		t.Views().Stash().Focus()
		t.Views().Main().
			ContainsLines(
				Contains("1 file changed +1 -0"),
				Contains("A file  +1 -0 +"),
			).
			Content(Contains("+ content"))
	},
})

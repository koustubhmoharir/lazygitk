package undo

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UndoCommitMadeOutsideLazygitWithoutRefresh = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Undo undoes a commit made outside lazygitk, even when the Commits list has not been refreshed",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file", "file-1")
		shell.Commit("one")
		shell.CreateFileAndAdd("file2", "file-2")
		shell.Commit("two")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().Focus().
			Lines(
				Contains("two").IsSelected(),
				Contains("one"),
			)

		// A commit made outside lazygitk, with no refresh of the list.
		t.Shell().CreateFileAndAdd("file3", "file-3")
		t.Shell().Commit("three")

		t.Views().Commits().
			Press(keys.Universal.Undo).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Undo")).
					Content(MatchesRegexp(`Are you sure you want to soft reset to '.*'\?`)).
					Confirm()
			}).
			Lines(
				Contains("two").IsSelected(),
				Contains("one"),
			)
	},
})

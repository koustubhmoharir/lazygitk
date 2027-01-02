package tag

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RefusedNameKeepsInput = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A tag name that git refuses keeps the panel open with the name and the message, and a valid name then creates the tag",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Press(keys.Commits.CreateTag).
			Tap(func() {
				t.ExpectPopup().CommitMessagePanel().
					Title(Equals("Tag name")).
					Type("bad..name").
					SwitchToDescription().
					Type("the message").
					SwitchToSummary().
					Confirm()
			}).
			Tap(func() {
				// The panel opens again with the typed name and the reason.
				t.ExpectPopup().CommitMessagePanel().
					Title(Equals("Tag name")).
					InitialText(Equals("bad..name"))
				t.ExpectToast(Equals("bad..name isn't a valid tag name."))
				t.ExpectPopup().CommitMessagePanel().
					Title(Equals("Tag name")).
					InitialText(Equals("bad..name")).
					Clear().
					Type("good-name").
					SwitchToDescription().
					Content(Equals("the message")).
					SwitchToSummary().
					Confirm()
			}).
			Lines(
				Contains("good-name").Contains("first commit"),
			)
	},
})

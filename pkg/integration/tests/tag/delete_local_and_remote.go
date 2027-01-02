package tag

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DeleteLocalAndRemote = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Create and delete both local and remote annotated tag",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CloneIntoRemote("origin")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Tags().
			Focus().
			IsEmpty().
			Press(keys.Universal.New).
			Tap(func() {
				t.ExpectPopup().CommitMessagePanel().
					Title(Equals("Tag name")).
					Type("new-tag").
					SwitchToDescription().
					Title(Equals("Message (optional; makes an annotated tag)")).
					Type("message").
					SwitchToSummary().
					Confirm()
			}).
			Lines(
				MatchesRegexp(`new-tag.*message`).IsSelected(),
			).
			Press(keys.Universal.Push).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Remote to push tag 'new-tag' to:")).
					Select(Contains("origin")).
					Confirm()
			}).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().
					Menu().
					Title(Equals("Delete new-tag?")).
					Select(Contains("Delete local and remote tag")).
					Confirm()
			}).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("Delete new-tag on which remote?")).
					Select(Contains("origin")).
					Confirm()
				t.ExpectToast(Equals("Deleted new-tag on origin"))
			}).
			IsEmpty().
			Tap(func() {
				t.Shell().AssertRemoteTagNotFound("origin", "new-tag")
			})
	},
})

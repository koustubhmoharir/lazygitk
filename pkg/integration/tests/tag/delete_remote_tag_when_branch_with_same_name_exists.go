package tag

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DeleteRemoteTagWhenBranchWithSameNameExists = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Delete a remote tag when a remote branch with the same name exists",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("initial commit")
		shell.CloneIntoRemote("origin")
		shell.CreateLightweightTag("xyz", "HEAD")
		shell.PushBranch("origin", "HEAD:refs/tags/xyz") // abusing PushBranch to push a tag
		shell.PushBranch("origin", "HEAD:refs/heads/xyz")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Tags().
			Focus().
			Lines(
				Contains("xyz").IsSelected(),
			).
			Press(keys.Universal.Remove)

		t.ExpectPopup().
			Menu().
			Title(Equals("Delete xyz?")).
			Select(Contains("Delete remote tag")).
			Confirm()

		t.ExpectPopup().Menu().
			Title(Equals("Delete xyz on which remote?")).
			Select(Contains("origin")).
			Confirm()

		t.ExpectToast(Equals("Deleted xyz on origin"))

		t.Shell().AssertRemoteTagNotFound("origin", "xyz")
	},
})

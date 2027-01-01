package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardSubmoduleChanges = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discarding changes to a submodule from an old commit.",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("Initial commit")
		shell.CloneIntoSubmodule("submodule", "submodule")
		shell.Commit("Add submodule")

		shell.AddFileInWorktreeOrSubmodule("submodule", "file", "content")
		shell.CommitInWorktreeOrSubmodule("submodule", "add file in submodule")
		shell.GitAdd("submodule")
		shell.Commit("Update submodule")

		shell.UpdateFileInWorktreeOrSubmodule("submodule", "file", "changed content")
		shell.CommitInWorktreeOrSubmodule("submodule", "change file in submodule")
		shell.GitAdd("submodule")
		shell.Commit("Update submodule again")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("Update submodule again").IsSelected(),
				Contains("Update submodule"),
				Contains("Add submodule"),
				Contains("Initial commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("M submodule").IsSelected(),
			).
			Press(keys.Universal.OptionMenu)

		// Discarding from a commit has no key: it runs from the palette, with its confirmation.
		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Filter("Discard").Confirm()

		t.ExpectPopup().Confirmation().
			Title(Equals("Remove from commit")).
			Content(Equals("Remove the changes to submodule from " + t.Git().GetCommitHash("HEAD")[:8] + " \"Update submodule again\"? The change will be lost.")).
			Confirm()

		t.Shell().RunCommand([]string{"git", "submodule", "update"})
		t.FileSystem().FileContent("submodule/file", Equals("content"))
	},
})

package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var DiscardRenamedFile = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Discard a renamed file from an old commit; both the new and the old path are handled so the rename is undone",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("original", "line1\nline2\nline3\nline4\nline5\n")
		shell.CreateFileAndAdd("other", "other content\n")
		shell.Commit("first commit")

		shell.RenameFileInGit("original", "renamed")
		shell.UpdateFileAndAdd("renamed", "line1\nline2 changed\nline3\nline4\nline5\n")
		shell.Commit("rename with modification")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("rename with modification").IsSelected(),
				Contains("first commit"),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("original → renamed").IsSelected(),
			).
			Press(keys.Universal.OptionMenu)

		// Discarding from a commit has no key: it runs from the palette, with its confirmation.
		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Filter("Discard").Confirm()

		t.ExpectPopup().Confirmation().
			Title(Equals("Remove from commit")).
			Content(Equals("Remove the changes to renamed from " + t.Git().GetCommitHash("HEAD")[:8] + " \"rename with modification\"? The change will be lost.")).
			Confirm()

		// The rename is undone: the commit no longer touches any file. (If only
		// the new path were discarded, the commit would still delete the old
		// path and show "D original" here instead.)
		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("(none)"),
			).
			PressEscape()

		// The working tree is clean; the original file is back at HEAD.
		t.Views().Files().
			IsEmpty()
	},
})

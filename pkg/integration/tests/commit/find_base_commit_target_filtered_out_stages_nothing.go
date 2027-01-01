package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var FindBaseCommitTargetFilteredOutStagesNothing = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "The commit finder finds a commit that the path filter hides, asks to remove the filter, and stages nothing",
	ExtraCmdArgs: []string{"-f=file2"},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch").
			EmptyCommit("1st commit").
			CreateFileAndAdd("file1", "file1 content\n").
			Commit("2nd commit").
			CreateFileAndAdd("file2", "file2 content\n").
			Commit("3rd commit").
			UpdateFile("file1", "file1 changed content")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The filter shows only the commit that touched file2.
		t.Views().Commits().
			Lines(
				Contains("3rd commit"),
			)

		t.Views().Files().
			Focus().
			Lines(
				Contains(" M file1"),
			).
			Press(keys.Files.FindBaseCommitForFixup)

		t.ExpectPopup().Menu().
			Title(Equals("Show in Commits")).
			Select(MatchesRegexp(`Remove the filter and show [0-9a-f]{8}$`)).
			Confirm()

		t.Views().Commits().
			IsFocused().
			Lines(
				Contains("3rd commit"),
				Contains("2nd commit").IsSelected(),
				Contains("1st commit"),
			)

		// Nothing was staged: the change is still unstaged.
		t.Views().Files().
			Focus().
			Lines(
				Contains(" M file1"),
			)
	},
})

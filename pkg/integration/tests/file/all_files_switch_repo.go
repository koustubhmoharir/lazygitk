package file

import (
	"path/filepath"

	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var AllFilesSwitchRepo = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Each repository has its own All files list, which is read again when the repository is opened again",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		otherRepo, _ := filepath.Abs("../other")
		config.GetAppState().RecentRepos = []string{otherRepo}
	},
	SetupRepo: func(shell *Shell) {
		shell.CloneNonBare("other")
		shell.CreateFile("only-here.txt", "x")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		openAllFiles := func() {
			t.Views().Files().Focus()
			t.GlobalPress(config.Keybinding{"v"})
			t.GlobalPress(config.Keybinding{"f"})
			t.Views().AllFiles().IsFocused()
		}
		switchToRepo := func(repo string) {
			t.GlobalPress(keys.Universal.OpenRecentRepos)
			t.ExpectPopup().Menu().Title(Equals("Recent repositories")).
				Select(Contains(repo)).Confirm()
			t.ExpectToast(Equals("Opened " + repo))
			t.Views().Status().Content(Contains(repo + " → master"))
		}

		openAllFiles()
		t.Views().AllFiles().Content(Contains("only-here.txt"))

		switchToRepo("other")
		openAllFiles()
		t.Views().AllFiles().Content(DoesNotContain("only-here.txt"))

		// The list is still open in the first repository, with the changes made meanwhile.
		t.Shell().CreateFile("../repo/meanwhile.txt", "x")
		switchToRepo("repo")
		t.Views().AllFiles().
			IsFocused().
			Content(Contains("only-here.txt").Contains("meanwhile.txt"))
	},
})

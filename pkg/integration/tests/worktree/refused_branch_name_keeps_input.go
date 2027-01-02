package worktree

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var RefusedBranchNameKeepsInput = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A branch name for a new worktree that exists or is invalid keeps the prompt open with the name, and a valid name then creates the worktree",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(config *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("mybranch")
		shell.CreateFileAndAdd("README.md", "hello world")
		shell.Commit("initial commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Branches().
			Focus().
			Lines(
				Contains("mybranch"),
			).
			Press(keys.Universal.NewWorktree).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("New worktree")).
					Select(Contains("New branch from mybranch")).
					Confirm()

				t.ExpectPopup().Prompt().
					Title(Equals("New branch and directory name:")).
					Type("mybranch").
					Confirm()

				// The prompt opens again with the typed name and the reason.
				t.ExpectPopup().Prompt().
					Title(Equals("New branch and directory name:")).
					InitialText(Equals("mybranch"))
				t.ExpectToast(Equals("A branch named mybranch already exists."))
				t.ExpectPopup().Prompt().
					Title(Equals("New branch and directory name:")).
					InitialText(Equals("mybranch")).
					Clear().
					Type("bad..name").
					Confirm()

				t.ExpectPopup().Prompt().
					Title(Equals("New branch and directory name:")).
					InitialText(Equals("bad..name"))
				t.ExpectToast(Equals("bad..name isn't a valid branch name."))
				t.ExpectPopup().Prompt().
					Title(Equals("New branch and directory name:")).
					InitialText(Equals("bad..name")).
					Clear().
					Type("newbranch").
					Confirm()

				t.ExpectPopup().Menu().
					Title(Equals("Where should the worktree be?")).
					Confirm()
				t.ExpectToast(Equals("Opened repo"))
			}).
			IsFocused().
			Lines(
				Contains("newbranch").IsSelected(),
				Contains("mybranch (worktree repo)"),
			)
	},
})

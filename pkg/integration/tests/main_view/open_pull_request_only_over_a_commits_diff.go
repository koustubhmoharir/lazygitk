package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var OpenPullRequestOnlyOverACommitsDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Opening a diff line in the pull request is offered over a commit's own diff, and refused over the other diffs the main view shows",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("file1", "one\nTWO\nthree\n")
		shell.Commit("second commit")

		shell.UpdateFile("file1", "one\nTWO\nTHREE\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		// The working tree's diff is no commit of a branch, so no pull request has a
		// view of it and the command isn't offered there at all.
		t.Views().Files().
			Focus().
			SelectedLine(Contains("file1")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			Press(keys.Universal.OptionMenu)

		// The command is listed, but over the working tree's diff it is not available,
		// and selecting it says why.
		palette := t.ExpectPopup().Menu().Title(Equals("Keybindings"))
		palette.Filter("Open the pull request at the selected line").Confirm()
		t.ExpectToast(Contains("Disabled: "))
		palette.Cancel()
		palette.Cancel()

		// Over a commit's diff it is offered, and says so where the branch has no pull
		// request to open.
		t.Views().Commits().
			Focus().
			SelectedLine(Contains("second commit")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("- two")).
			Press(keys.Commits.OpenPullRequestInBrowser)

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("No pull request was found for this branch.")).
			Confirm()
	},
})

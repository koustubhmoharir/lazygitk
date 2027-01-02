package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UpdateWarnsAboutCommitsOnNoBranch = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Updating or discarding warns before leaving commits of a submodule on no branch",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("sub", "sub")
		shell.Commit("add submodule")
		shell.RunCommand([]string{"git", "-C", "sub", "checkout", "--detach"})
		shell.RunCommand([]string{"git", "-C", "sub", "commit", "--allow-empty", "-m", "orphan"})
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		// The menu of x names the commits by path; the update question says they are there.
		warning := Contains("1 commit in sub is on no branch and may become unreachable.")
		updateWarning := Contains("1 commit there is on no branch and may become unreachable.").Contains("will be checked out in sub.")

		t.Views().Files().IsFocused().
			Lines(
				Contains("sub (submodule)").IsSelected(),
			).
			Press(config.Keybinding{"x"}).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("sub")).
					Content(warning).
					Cancel()
			}).
			Press(config.Keybinding{"g"}).
			Tap(func() { updateFromPrefixMenu(t) }).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Update the submodule?")).
					Content(updateWarning).
					Cancel()
			}).
			Lines(
				Contains("sub (submodule)").IsSelected(),
			).
			Press(config.Keybinding{"g"}).
			Tap(func() { updateFromPrefixMenu(t) }).
			Tap(func() {
				t.ExpectPopup().Confirmation().
					Title(Equals("Update the submodule?")).
					Content(updateWarning).
					Confirm()
			}).
			IsEmpty()
	},
})

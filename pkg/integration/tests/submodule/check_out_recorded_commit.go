package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var CheckOutRecordedCommit = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "x on a clean submodule at another, staged commit checks out the commit that HEAD records, without a stash; x on a commit that is only staged unstages it",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  func(cfg *config.AppConfig) {},
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("sub", "sub")
		shell.CloneIntoSubmodule("staged", "staged")
		shell.Commit("add submodules")
		// Staged in the parent, then the submodule went back to HEAD's commit.
		shell.RunCommand([]string{"git", "-C", "staged", "commit", "--allow-empty", "-m", "staged change"})
		shell.RunCommand([]string{"git", "add", "staged"})
		shell.RunCommand([]string{"git", "-C", "staged", "checkout", "--detach", "HEAD~1"})
		shell.RunCommand([]string{"git", "-C", "sub", "commit", "--allow-empty", "-m", "submodule change"})
		shell.RunCommand([]string{"git", "add", "sub"})
		shell.CloneIntoSubmodule("new", "new")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().IsFocused().
			// HEAD has no commit to take a new submodule back to.
			NavigateToLine(Contains("new (submodule)")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectToast(Contains("Disabled: HEAD records no submodule at this path"))
			}).
			NavigateToLine(Contains("staged (submodule)")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("staged")).
					Select(Contains("Unstage the new commit")).
					Confirm()
			}).
			Content(DoesNotContain("staged (submodule)")).
			NavigateToLine(Contains("sub (submodule)")).
			Press(keys.Universal.Remove).
			Tap(func() {
				t.ExpectPopup().Menu().
					Title(Equals("sub")).
					Select(MatchesRegexp(`Check out recorded commit [0-9a-f]{8} first commit`)).
					Tooltip(Contains("Also unstages the submodule's new commit.")).
					Confirm()
			}).
			Content(DoesNotContain("sub (submodule)"))

		t.Views().Stash().IsEmpty()

		t.Views().Submodules().Focus().
			NavigateToLine(Equals("sub")).
			PressEnter()

		t.ExpectToast(Equals("Opened sub"))
		t.Views().Commits().Lines(
			Contains("first commit").IsSelected(),
		)
		t.Views().Stash().IsEmpty()
	},
})

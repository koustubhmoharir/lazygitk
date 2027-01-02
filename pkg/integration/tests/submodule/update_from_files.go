package submodule

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var UpdateFromFiles = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Update a submodule that is behind its recorded commit with g u s in Files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  useDefaultKeys,
	SetupRepo: func(shell *Shell) {
		shell.EmptyCommit("first commit")
		shell.CloneIntoSubmodule("sub", "sub")
		shell.Commit("add submodule")
		shell.RunCommand([]string{"git", "-C", "sub", "commit", "--allow-empty", "-m", "submodule change"})
		shell.GitAddAll()
		shell.Commit("record submodule change")
		// What switching the parent's branch leaves behind.
		shell.RunCommand([]string{"git", "-C", "sub", "checkout", "--detach", "HEAD~1"})
		shell.CreateFile("other_file", "")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		t.Views().Files().IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  ?? other_file"),
				Equals("   M sub (submodule)"),
			).
			// An ordinary file has nothing to update.
			NavigateToLine(Contains("other_file")).
			Press(config.Keybinding{"g"}).
			Tap(func() {
				t.ExpectPopup().Menu().Title(Equals("g")).Content(DoesNotContain("Update")).Cancel()
			}).
			NavigateToLine(Contains("sub (submodule)")).
			Press(config.Keybinding{"g"}).
			Tap(func() { updateFromPrefixMenu(t) }).
			Lines(
				Equals("?? other_file").IsSelected(),
			)

		t.Views().Submodules().Focus().
			Press(config.Keybinding{"g"}).
			Tap(func() { updateFromPrefixMenu(t) }).
			Tap(func() {
				t.ExpectToast(Equals("sub is already at the commit that this repository records."))
			}).
			PressEnter()

		t.ExpectToast(Equals("Opened sub"))
		t.Views().Branches().Lines(
			Contains("master").IsSelected(),
		)
		t.Views().Commits().Lines(
			Contains("submodule change").IsSelected(),
			Contains("first commit"),
		)
	},
})

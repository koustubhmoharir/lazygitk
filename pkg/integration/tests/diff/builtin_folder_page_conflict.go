package diff

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuiltinFolderPageConflict = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "A folder's page says a conflicted file is not shown there, opens it to be resolved with Enter, and lists only the files that Files shows while a merge filters them to the conflicting ones",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  setupBuiltinEditConfig,
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("src")
		shell.NewBranch("original-branch")
		shell.EmptyCommit("one")
		shell.CreateFileAndAdd("src/file", "original\n")
		shell.Commit("original")
		shell.NewBranch("current-change-branch")
		shell.UpdateFileAndAdd("src/file", "current\n")
		shell.Commit("first change")
		shell.Checkout("original-branch")
		shell.NewBranch("incoming-change-branch")
		shell.UpdateFileAndAdd("src/file", "incoming\n")
		shell.Commit("second change")
		shell.Checkout("current-change-branch")
		shell.RunCommandExpectError([]string{"git", "merge", "--no-edit", "incoming-change-branch"})

		// Files shows only the conflicting files while the merge goes on, so this untracked file is not listed.
		shell.CreateFile("src/new.txt", "fresh\n")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Files().
			IsFocused().
			NavigateToLine(Contains("src"))
		pressEditPath(t, t.Views().Files(), "t", "d", "n")
		t.ExpectToast(Equals("Diff renderer: built-in (2 of 2)"))
		t.Views().Files().PressEnter()

		t.Views().Main().
			IsFocused().
			Content(Contains("U src/file")).
			Content(Contains("Conflict: not shown here")).
			Content(DoesNotContain("new.txt")).
			Content(DoesNotContain("<<<<<<<")).
			NavigateToLine(Contains("Conflict: not shown here")).
			PressEnter()

		// Enter on the conflicted file opens it to be resolved, as Enter in Files does.
		t.Views().MergeWorkspace().IsFocused().Content(Contains("Unresolved"))
	},
})

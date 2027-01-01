package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var MovePatchToNewCommitBefore = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Move a patch from a commit to a new commit before the source",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateDir("dir")
		shell.CreateFileAndAdd("dir/file1", "file1 content")
		shell.CreateFileAndAdd("dir/file2", "file2 content")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("dir/file1", "file1 content with old changes")
		shell.DeleteFileAndAdd("dir/file2")
		shell.CreateFileAndAdd("dir/file3", "file3 content")
		shell.Commit("commit to move from")

		shell.UpdateFileAndAdd("dir/file1", "file1 content with new changes")
		shell.Commit("third commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("third commit").IsSelected(),
				Contains("commit to move from"),
				Contains("first commit"),
			).
			SelectNextItem().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("dir").IsSelected(),
				Contains("  M file1"),
				Contains("  D file2"),
				Contains("  A file3"),
			)

		// A selection stays within one file's diff, so each file's lines are taken from its own diff.
		shared.TakeCommitFileLines(t, keys, "file1", Contains("- file1 content"), Contains("+ file1 content with old changes"))
		shared.TakeCommitFileLines(t, keys, "file2", Contains("- file2 content"))

		// The last lines are taken without leaving the diff, which keeps the focus there after the move.
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file3")).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+ file3 content")).
			PressTogglePatchLines()

		t.Views().Information().Content(Contains("Building patch"))
		t.Common().SelectPatchOption(Contains("Move patch into new commit before the original commit"))

		t.ExpectPopup().CommitMessagePanel().
			InitialText(Equals("")).
			Type("new commit").Confirm()

		// Fork: the action started in the focused custom patch main view, so focus stays there.
		t.Views().Main().IsFocused().Content(Contains("No changed files"))
		t.Views().Secondary().IsInvisible()
		// The successful move uses up the message, so no draft is left behind.
		t.FileSystem().PathNotPresent(".git/LAZYGITK_COMMIT_DRAFTS")

		t.Views().Commits().
			Focus().
			Lines(
				Contains("third commit"),
				Contains("commit to move from").IsSelected(),
				Contains("new commit"),
				Contains("first commit"),
			).
			SelectNextItem().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("dir").IsSelected(),
				Contains("  M file1"),
				Contains("  D file2"),
				Contains("  A file3"),
			).
			PressEscape()

		t.Views().Commits().
			IsFocused().
			SelectPreviousItem().
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("(none)"),
			)
	},
})

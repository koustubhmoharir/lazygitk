package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ApplyCustomPatchInReverseWithConflict = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Apply a multi-file custom patch in reverse when one file conflicts",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
		config.GetUserConfig().Git.AutoStageResolvedConflicts = true
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content\n")
		shell.CreateFileAndAdd("file2", "file2 content\n")
		shell.Commit("first commit")
		shell.UpdateFileAndAdd("file1", "file1 content\nmore file1 content\n")
		shell.UpdateFileAndAdd("file2", "file2 content\nmore file2 content\n")
		shell.Commit("second commit")
		shell.UpdateFileAndAdd("file1", "file1 content\nmore file1 content\neven more file1\n")
		shell.Commit("third commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("third commit").IsSelected(),
				Contains("second commit"),
				Contains("first commit"),
			).
			NavigateToLine(Contains("second commit")).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Equals("▼ /").IsSelected(),
				Equals("  M file1"),
				Equals("  M file2"),
			).
			NavigateToLine(Contains("file1")).
			Press(keys.Universal.FocusMainView)

		// A selection cannot go from one file's diff into another, so each file's line goes in from its own diff.
		t.Views().Main().
			IsFocused().
			SelectedLines(Contains("+ more file1 content")).
			PressTogglePatchLines().
			PressEscape()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file2")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			NavigateToLine(Contains("+ more file2 content")).
			PressTogglePatchLines()

		t.Views().Information().Content(Contains("Building patch"))
		t.Views().Secondary().Content(Contains("+more file1 content").Contains("+more file2 content"))
		t.Common().SelectPatchOption(Contains("Apply patch in reverse"))

		t.ExpectPopup().Alert().
			Title(Equals("Error")).
			Content(Contains("Applied patch to 'file1' with conflicts.")).
			Confirm()

		t.Views().Files().
			Focus().
			Lines(
				Equals("UU file1").IsSelected(),
			)

		t.FileSystem().FileContent("file1", Contains("file1 content\n<<<<<<< ours\nmore file1 content\neven more file1\n=======\n>>>>>>> theirs"))
		// the incoming side, theirs
		t.Common().TakeConflictedFileSide(keys.Universal.Remove, "file1", "k")

		t.Views().Files().
			Focus().
			Lines(
				Equals("▼ /"),
				Equals("  M  file1").IsSelected(),
				Equals("  M  file2"),
			)
		t.Views().Main().ContainsLines(
			Contains("1 1   file1 content"),
			Contains("- more file1 content"),
			Contains("- even more file1"),
		)
	},
})

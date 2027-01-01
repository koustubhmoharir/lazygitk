package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var BuildPatchFromAWholeCommitsDiff = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Take lines of two files of a commit into one custom patch, each from its file's diff in the commit's files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "one\ntwo\nthree\n")
		shell.CreateFileAndAdd("file2", "alpha\nbeta\ngamma\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("file1", "one\nTWO\nthree\n")
		shell.UpdateFileAndAdd("file2", "alpha\nBETA\ngamma\n")
		shell.Commit("second commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("second commit").IsSelected(),
				Contains("first commit"),
			).
			PressEnter()

		// A commit's lines go into the patch from each file's diff, so the files are opened one after the other.
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file1")).
			Press(keys.Universal.FocusMainView)

		// The removed line and the added line of the change go in together.
		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- two"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- two"),
				Contains("+ TWO"),
			).
			PressTogglePatchLines()

		t.Views().Main().PressEscape()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file2")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(
				Contains("- beta"),
			).
			Press(keys.Universal.RangeSelectDown).
			SelectedLines(
				Contains("- beta"),
				Contains("+ BETA"),
			).
			PressTogglePatchLines()

		// The patch spans both files.
		t.Views().Secondary().
			Content(Contains("file1")).
			Content(Contains("file2")).
			ContainsLines(
				Contains("-two"),
				Contains("+TWO"),
				Contains(" three"),
			).
			ContainsLines(
				Contains("-beta"),
				Contains("+BETA"),
				Contains(" gamma"),
			)

		// Applying it to the working tree puts both files' changes there, which is the
		// proof that the patch really holds what the preview says it does.
		t.Common().SelectPatchOption(Contains("Apply patch in reverse"))

		t.Views().Files().
			Focus().
			ContainsLines(
				Contains("M").Contains("file1"),
				Contains("M").Contains("file2"),
			)
	},
})

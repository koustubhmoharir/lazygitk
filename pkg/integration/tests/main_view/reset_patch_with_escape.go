package main_view

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

var ResetPatchWithEscape = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Escape from the focused commit diff up to the top level, and reset the custom patch after a confirmation that counts its files",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig: func(config *config.AppConfig) {
		config.GetUserConfig().Gui.UseHunkModeInDiffView = false
	},
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content")
		shell.CreateFileAndAdd("file2", "file2 content")
		shell.Commit("first commit")
	},
	Run: func(t *TestDriver, keys config.KeybindingConfig) {
		t.Views().Commits().
			Focus().
			Lines(
				Contains("first commit").IsSelected(),
			).
			PressEnter()

		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file1")).
			Press(keys.Universal.FocusMainView)

		t.Views().Main().
			IsFocused().
			SelectedLines(Contains("+ file1 content")).
			PressTogglePatchLines()

		t.Views().Information().Content(Contains("Building patch"))

		// Leave the focused diff and then the commit files panel. Escape at the top
		// level gives up the patch, once that is confirmed.
		t.Views().Main().PressEscape()
		t.Views().CommitFiles().IsFocused().PressEscape()
		t.Views().Commits().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Discard the custom patch?")).Content(Equals("The patch has 1 file.")).Cancel()
		t.Views().Information().Content(Contains("Building patch"))

		// The count follows the patch.
		t.Views().Commits().IsFocused().PressEnter()
		t.Views().CommitFiles().IsFocused().NavigateToLine(Contains("file2")).PressPrimaryAction()
		t.Views().CommitFiles().PressEscape()
		t.Views().Commits().IsFocused().PressEscape()
		t.ExpectPopup().Confirmation().Title(Equals("Discard the custom patch?")).Content(Equals("The patch has 2 files.")).Confirm()

		t.Views().Information().Content(DoesNotContain("Building patch"))
	},
})

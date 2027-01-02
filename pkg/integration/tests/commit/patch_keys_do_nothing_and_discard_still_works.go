package commit

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var PatchKeysDoNothingAndDiscardStillWorks = NewIntegrationTest(NewIntegrationTestArgs{
	Description:  "Space and g h do nothing in a commit's files and over its diff, and discarding a file's changes from the commit still works from the palette",
	ExtraCmdArgs: []string{},
	Skip:         false,
	SetupConfig:  shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.CreateFileAndAdd("file1", "file1 content\n")
		shell.Commit("first commit")

		shell.UpdateFileAndAdd("file1", "file1 changed\n")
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

		// Space in Commit files runs nothing, and the selection stays where it is.
		t.Views().CommitFiles().
			IsFocused().
			NavigateToLine(Contains("file1")).
			Press(keys.Universal.Select)
		t.Views().CommitFiles().
			Lines(
				Contains("M file1").IsSelected(),
			)
		t.Views().Confirmation().IsInvisible()

		// g h runs nothing in Commit files either. The g menu stays open after h, as it does
		// after any key it doesn't have, so Escape closes it.
		t.Views().CommitFiles().
			Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.Views().Menu().PressEscape()
		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("M file1").IsSelected(),
			)

		// Over the commit's diff, Space and g h also do nothing, and the diff is unchanged.
		t.Views().CommitFiles().
			Press(keys.Universal.Select).
			Press(keys.Universal.FocusMainView)
		t.Views().Main().
			IsFocused().
			Content(Contains("file1 changed"))
		t.Views().Main().
			Press(keys.Universal.Select)
		t.Views().Main().
			Press(config.Keybinding{"g"})
		t.Views().Menu().Press(config.Keybinding{"h"})
		t.Views().Menu().PressEscape()
		t.Views().Main().
			IsFocused().
			Content(Contains("file1 changed"))
		t.Views().Confirmation().IsInvisible()

		// Discarding the file's changes from the commit still works, from the palette.
		t.Views().Main().PressEscape()
		t.Views().CommitFiles().
			IsFocused().
			Press(keys.Universal.OptionMenu)
		t.ExpectPopup().Menu().Title(Equals("Keybindings")).Filter("Discard").Confirm()
		t.ExpectPopup().Confirmation().
			Title(Equals("Remove from commit")).
			Content(Equals("Remove the changes to file1 from " + t.Git().GetCommitHash("HEAD")[:8] + " \"second commit\"? The change will be lost.")).
			Confirm()

		t.Views().CommitFiles().
			IsFocused().
			Lines(
				Contains("(none)"),
			)
	},
})

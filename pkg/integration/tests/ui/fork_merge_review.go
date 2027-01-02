package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkMergeReview = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Review a merge without modifying history, then edit Work",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo:   shared.CreateMergeCommit,
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		merge := t.Git().GetCommitHash("HEAD")[:8]
		press := func(keys ...string) {
			for _, k := range keys {
				t.GlobalPress(config.Keybinding{k})
			}
		}
		commits := t.Views().Commits().Focus()
		view := t.Views().MergeWorkspace()

		// A review opened on a single file has no list, so leaving it is confirmed.
		commits.PressEnter()
		t.Views().CommitFiles().IsFocused().NavigateToLine(Contains("file"))
		press("d", "m")
		t.ExpectPopup().Menu().Title(Equals("Compare the merge with"))
		press("m")
		view.IsFocused().Content(Contains("Final"))
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).Content(Contains(merge)).Cancel()
		view.IsFocused()
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).Content(Contains(merge)).Confirm()
		t.Views().CommitFiles().IsFocused()
		// With unsaved edits, their question is the only one.
		press("d", "m", "w", "<enter>", "T", "<esc>", "<esc>")
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Select(Contains("Discard")).Confirm()
		t.Views().CommitFiles().IsFocused().PressEscape()

		commits.IsFocused()
		press("d", "m")
		t.ExpectPopup().Menu().Title(Equals("Compare the merge with"))
		press("m")
		t.Views().CommitFiles().IsFocused().SelectedLine(Contains("file"))
		t.Views().Options().Content(Contains("Category").Contains("Glob"))
		view.IsVisible().Content(Contains("Final"))
		t.ClickHint("Enter Open")
		view.IsFocused().Title(Contains("Review"))
		t.ExpectScreenMode(types.SCREEN_FULL, types.SCREEN_AREA_MAIN)
		press("-")
		t.Views().CommitFiles().HasScreenArea()
		press("+")
		t.ExpectScreenMode(types.SCREEN_FULL, types.SCREEN_AREA_MAIN)
		t.ClickHint("Layout")
		t.Views().Menu().SelectedLine(Contains("J K / F"))
		t.Views().Tooltip().IsVisible().Content(Contains("├─────┴─────┤"))
		press("<up>")
		t.Views().Tooltip().Content(Contains("├─────┬─────┤"))
		press("<esc>")
		press("<enter>")
		t.ExpectToast(Equals("Final is a commit here, so it can't be edited."))
		press("\\", "j", "r", "k")
		view.Content(Contains("vs K"))
		press("\\")
		t.Views().Menu().SelectedLine(Contains("B J / K F"))
		press("<esc>")
		press("<esc>")
		t.Views().CommitFiles().IsFocused()
		t.ExpectScreenMode(types.SCREEN_NORMAL, types.SCREEN_AREA_SIDE)
		press("w", "g")
		t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("file").Confirm()
		t.Views().CommitFiles().Title(Contains("file")).PressEscape()
		press("w", "s")
		t.ExpectPopup().Menu().Title(Equals("Filter the files of the merge")).Cancel()
		// Leaving the list is confirmed too.
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).Content(Contains(merge)).Cancel()
		t.Views().CommitFiles().IsFocused()
		press("<esc>")
		t.ExpectPopup().Confirmation().Title(Equals("Leave the merge review?")).Content(Contains(merge)).Confirm()
		commits.IsFocused()
		press("d", "m", "w", "<enter>")
		view.IsVisible().Content(Contains("Final Work"))
		press("<enter>", "T", "<esc>", "<esc>")
		t.ExpectPopup().Menu().Title(Equals("Unsaved changes")).Cancel()
		view.IsFocused()
		press("<c-s>")
		t.FileSystem().FileContent("file", Contains("TSecond Change"))
		press("<esc>")
		t.Views().CommitFiles().IsFocused().SelectedLine(Contains("file"))
		t.Views().Options().Content(Contains("Category").Contains("Glob"))
		press("w", "s", "7")
		view.Content(Contains("vs Merge"))
		press("<enter>", "\\")
		t.Views().Menu().SelectedLine(Contains("Merge vs Final"))
	},
})

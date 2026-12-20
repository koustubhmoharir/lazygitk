package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkMergeReview = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Review a merge without modifying history, then edit Work",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo:   shared.CreateMergeCommit,
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		press := func(keys ...string) {
			for _, k := range keys {
				t.GlobalPress(config.Keybinding{k})
			}
		}
		commits := t.Views().Commits().Focus()
		press("d", "b")
		view := t.Views().MergeWorkspace().IsVisible().Content(Contains("Choose Final"))
		press("m")
		view.Content(Contains("Filter").Contains("file"))
		press("<enter>")
		view.Content(Contains("Review").Contains("Final"))
		press("<enter>")
		view.Content(Contains("only Work is editable"))
		press("\\", "j", "r", "k")
		view.Content(Contains("vs K"))
		press("<esc>", "<esc>")
		view.IsInvisible()
		commits.IsFocused()
		press("d", "b", "w", "<enter>")
		view.IsVisible().Content(Contains("Final Work"))
		press("<enter>", "T", "<esc>", "<c-s>")
		t.FileSystem().FileContent("file", Contains("TSecond Change"))
	},
})

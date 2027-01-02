package ui

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
	"github.com/jesseduffield/lazygit/pkg/integration/tests/shared"
)

var ForkMergeFilters = NewIntegrationTest(NewIntegrationTestArgs{
	Description: "Match merge layouts to file categories and unwind filters in reverse order",
	SetupConfig: shared.UseDefaultKeymap,
	SetupRepo: func(shell *Shell) {
		shell.NewBranch("first").EmptyCommit("base").
			NewBranch("second").CreateFileAndAdd("b.txt", "B").CreateFileAndAdd("c.txt", "C").Commit("second change").
			Checkout("first").CreateFileAndAdd("a.txt", "A").Commit("first change").Merge("second")
	},
	Run: func(t *TestDriver, _ config.KeybindingConfig) {
		press := func(keys ...string) {
			for _, k := range keys {
				t.GlobalPress(config.Keybinding{k})
			}
		}
		glob := func() {
			press("w", "g")
			t.ExpectPopup().Prompt().Title(Contains("Filter files by pattern:")).Type("b.txt").Confirm()
		}
		t.Views().Commits().Focus()
		press("d", "m", "m")
		list := t.Views().CommitFiles().IsFocused()
		press("w", "s")
		t.Views().Menu().Content(Contains("first change").Contains("second change"))
		press("2")
		list.Title(Contains("Final differs from J")).SelectedLine(Contains("b.txt"))
		view := t.Views().MergeWorkspace().IsVisible().Content(Contains("vs J"))
		press("<enter>", "\\")
		t.Views().Menu().SelectedLine(Contains("J vs Final"))
		press("j", "<esc>")
		list.IsFocused().NavigateToLine(Contains("c.txt"))
		view.Content(Contains("Base"))
		glob()
		list.Title(Contains("b.txt"))
		press("<esc>")
		list.Title(Contains("Final differs from J"))
		press("<esc>")
		list.Title(Contains("Merge review"))
		press("w", "s", "3")
		list.SelectedLine(Contains("a.txt"))
		view.Content(Contains("vs K"))
		press("<esc>")
		glob()
		press("w", "s", "2")
		list.Title(Contains("Final differs from J"))
		press("<esc>")
		list.Title(Contains("b.txt").Contains("Merge review"))
		press("<esc>")
		list.Title(Contains("Merge review")).Content(Contains("a.txt").Contains("c.txt"))
		press("<enter>", "\\")
		t.Views().Menu().SelectedLine(Contains("J K / F"))
	},
})

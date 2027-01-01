package shared

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// TakeCommitFileLines puts the given consecutive lines of a commit's file into the custom patch, or takes them
// out, as a user does: the file is opened from the commit's files, the lines are selected in its diff (Shift+Down
// extends the selection), g h t toggles them, and Escape goes back to the commit's files. The lines are matched in
// order, so the first one is selected and the others follow it.
func TakeCommitFileLines(t *TestDriver, keys config.KeybindingConfig, file string, lines ...*TextMatcher) {
	t.Views().CommitFiles().
		IsFocused().
		NavigateToLine(Contains(file)).
		Press(keys.Universal.FocusMainView)

	main := t.Views().Main().
		IsFocused().
		NavigateToLine(lines[0]).
		SelectedLine(lines[0])
	for range lines[1:] {
		main.Press(keys.Universal.RangeSelectDown)
	}
	main.SelectedLines(lines...).
		PressTogglePatchLines().
		PressEscape()
}

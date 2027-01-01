package shared

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

// The merge editor scenarios of a file that changed on disk. file1 of CreateMergeConflictFiles has one
// conflict; another program writes MergeOutsideChange to it while the editor has it open.
const (
	MergeConflictedFile = "file1"
	MergeOutsideChange  = "outside\n"
)

// OpenMergeConflictFile opens file1 from Files in the merge editor, which then has the focus.
func OpenMergeConflictFile(t *TestDriver) {
	t.Common().PretendMergeOrRebaseStartedInLazygit()
	t.Views().Files().
		IsFocused().
		Lines(
			Equals("▼ /").IsSelected(),
			Equals("  UU file1"),
			Equals("  UU file2"),
		).
		SelectNextItem().
		PressEnter()
	t.Views().MergeWorkspace().IsFocused()
}

// TakeIncomingMergeConflict takes the incoming side of the conflict, which leaves an unsaved edit.
func TakeIncomingMergeConflict(t *TestDriver) {
	t.GlobalPress(config.Keybinding{"x"})
	t.GlobalPress(config.Keybinding{"k"})
}

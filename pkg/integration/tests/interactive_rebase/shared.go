package interactive_rebase

import (
	"github.com/jesseduffield/lazygit/pkg/config"
	. "github.com/jesseduffield/lazygit/pkg/integration/components"
)

func handleConflictsFromSwap(t *TestDriver, keys config.KeybindingConfig, expectedCommand string, selectConflict bool) {
	t.Common().AcknowledgeConflicts()

	// If the conflict comes from directly moving a commit, we want to keep the moved commit
	// selected, so selectConflict is false. In other cases (e.g. a conflict after "continue
	// rebase") we want to select the conflict commit.
	commitTwoMatcher := Contains("pick").Contains("commit two")
	conflictMatcher := Contains(expectedCommand).Contains("<-- CONFLICT --- commit three")
	if selectConflict {
		conflictMatcher.IsSelected()
	} else {
		commitTwoMatcher.IsSelected()
	}

	t.Views().Commits().
		Lines(
			Contains("─── Pending rebase todos"),
			commitTwoMatcher,
			conflictMatcher,
			Contains("─── Commits"),
			Contains("commit one"),
		)

	t.Views().Files().
		IsFocused().
		Lines(
			Contains("UU myfile"),
		)

	t.FileSystem().FileContent("myfile", Contains("<<<<<<< HEAD\none\n=======\nthree\n>>>>>>>"))
	// pick "three", the incoming side
	t.Common().TakeConflictedFileSide(keys.Universal.Remove, "myfile", "k")

	t.Common().ContinueOnConflictsResolved("rebase")

	t.Common().AcknowledgeConflicts()

	t.Views().Files().
		IsFocused().
		Lines(
			Contains("UU myfile"),
		)

	t.FileSystem().FileContent("myfile", Contains("<<<<<<< HEAD\nthree\n=======\ntwo\n>>>>>>>"))
	// pick "two", the incoming side
	t.Common().TakeConflictedFileSide(keys.Universal.Remove, "myfile", "k")

	t.Common().ContinueOnConflictsResolved("rebase")

	t.Views().Commits().
		Focus().
		Lines(
			Contains("commit two").IsSelected(),
			Contains("commit three"),
			Contains("commit one"),
		).
		Tap(func() {
			t.Views().Main().ContainsLines(Contains("- three"), Contains("+ two"))
		}).
		SelectNextItem().
		Tap(func() {
			t.Views().Main().ContainsLines(Contains("- one"), Contains("+ three"))
		})
}

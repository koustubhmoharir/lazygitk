package custom_commands

import "github.com/jesseduffield/lazygit/pkg/commands/models"

// Fork: the commit lists can hold an explicit selection, and the simplified graph
// collapses commits. A custom command must not act on a commit that is not selected, or
// leave out one that is, so a placeholder that can't say what is selected has no value.

// commitSelectionList is what a commit list tells about its selection.
type commitSelectionList interface {
	HasCommitSet() bool
	CommitSelectionCounts() (selected int, notShown int)
	GetSelectedItems() ([]*models.Commit, int, int)
}

// singleCommit is commit, the one that the cursor of list is on, or nil when list holds
// an explicit selection.
func singleCommit(list commitSelectionList, commit *models.Commit) *models.Commit {
	if list.HasCommitSet() {
		return nil
	}
	return commit
}

// commitRangeOfSelection is the selection of list as a range. It is nil, and reports so,
// when the selection has commits that the list doesn't show, or is not one uninterrupted
// stretch of it.
func commitRangeOfSelection(list commitSelectionList) (*CommitRange, bool) {
	commits, first, last := list.GetSelectedItems()
	if _, notShown := list.CommitSelectionCounts(); notShown > 0 ||
		(len(commits) > 0 && last-first+1 != len(commits)) {
		return nil, true
	}
	return makeCommitRange(commits, first, last), false
}

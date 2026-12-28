package helpers

import (
	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/context"
	"github.com/jesseduffield/lazygit/pkg/gui/context/traits"
	"github.com/samber/lo"
)

// Fork: what a refresh of Commits keeps of the selection, besides upstream's restoring of
// its two ends by their hashes.

// captureCommitsSelection notes the selection on commits, the list that is about to be
// replaced. A cursor alone stays on the commit that it was on, which in the simplified
// graph is not necessarily the newest of its row: the stored index can be any of them.
func captureCommitsSelection(list *context.LocalCommitsContext, commits []*models.Commit) *localCommitSelectionRange {
	selectedIdx, rangeStartIdx, mode := list.GetSelectionRangeAndMode()
	if !list.IsSelectingRange() {
		selectedIdx, _ = list.RawSelectionRange()
		rangeStartIdx = selectedIdx
	}
	selection := captureLocalCommitSelectionRange(commits, selectedIdx, rangeStartIdx, mode)
	if selection != nil && list.IsSelectingRange() {
		start, end := list.GetSelectionRange()
		if start >= 0 && end < len(commits) {
			selection.run = commits[start : end+1]
		}
	}
	return selection
}

// keepRunMembership runs once commits has replaced the list. A run is restored by its
// ends, which is only right when the same commits lie between them: another order, or a
// fetched commit, would change what is selected. Then the run's commits join the set,
// and the selection to restore is the cursor alone. A run that had or now has pending
// entries of a rebase is restored as upstream does: starting a rebase puts update-ref
// entries between its commits, and the entries change as the rebase goes on.
func keepRunMembership(list *context.LocalCommitsContext, commits []*models.Commit, selection *localCommitSelectionRange) {
	pending := func(commit *models.Commit) bool { return commit.IsTODO() || commit.Hash() == "" }
	if selection == nil || selection.run == nil || lo.SomeBy(selection.run, pending) {
		return
	}
	selectedIdx, rangeStartIdx, found := findLocalCommitSelectionRange(commits, selection)
	if !found {
		// Rewritten ends: the run stays at its indices
		return
	}
	between := commits[min(selectedIdx, rangeStartIdx) : max(selectedIdx, rangeStartIdx)+1]
	if lo.SomeBy(between, pending) {
		return
	}
	hash := func(commit *models.Commit, _ int) string { return commit.Hash() }
	missing, added := lo.Difference(lo.Map(selection.run, hash), lo.Map(between, hash))
	if len(missing) == 0 && len(added) == 0 {
		return
	}

	list.KeepRunInSet(selection.run)
	selection.rangeStartHash, selection.rangeStartIsTODO = selection.selectedHash, selection.selectedIsTODO
	selection.mode = traits.RangeSelectModeNone
}

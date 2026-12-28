package context

import (
	"slices"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
	"github.com/jesseduffield/lazygit/pkg/gui/commitrows"
	"github.com/samber/lo"
)

// Fork: how rows of the simplified graph are expanded and collapsed: by Right and Left,
// by going to a hidden commit, and after history is rewritten.

// expandRowAt gives all the commits of the row that holds index rows of their own.
func (self *LocalCommitsViewModel) expandRowAt(index int) {
	start, end := self.RowOf(index)
	if start == end {
		return
	}
	self.expandCommits(commitHashes(self.getModel()[start : end+1]))
}

// ExpandCursorRow is Right. The set and a run keep their commits; a cursor alone goes
// to the newest commit of the row. It reports whether there was a row to expand.
func (self *LocalCommitsViewModel) ExpandCursorRow() bool {
	if !self.CursorOnCollapsedRow() {
		return false
	}
	index := self.GetSelectedLineIdx()
	if !self.IsSelectingRange() {
		// The stored index can be any commit of the row
		self.ListViewModel.SetSelectedLineIdx(index)
	}
	self.expandRowAt(index)
	return true
}

// collapsePlan is what Left does to the sequence of the cursor's commit.
type collapsePlan struct {
	sequence commitrows.Span
	// keep holds the commits of the sequence that have rows of their own afterwards
	keep []int
	// whollySelected is set when the set and the run hold the whole sequence
	whollySelected bool
}

// planCollapse returns false when Left has nothing to do.
func (self *LocalCommitsViewModel) planCollapse() (collapsePlan, bool) {
	if self.simplifiedRows() == nil {
		return collapsePlan{}, false
	}
	sequence, found := commitrows.SequenceAt(self.simplified.sequences, self.GetSelectedLineIdx())
	if !found {
		return collapsePlan{}, false
	}

	commits := self.simplified.commits
	// A cursor alone is not a selection
	runStart, runEnd := -1, -1
	if self.IsSelectingRange() {
		runStart, runEnd = self.GetSelectionRange()
	}
	selected := func(i int) bool {
		return (i >= runStart && i <= runEnd) || self.multiSelect.hashes[commits[i].Hash()]
	}
	plan := collapsePlan{
		sequence:       sequence,
		keep:           commitrows.IndexesToKeepExpanded(sequence, selected),
		whollySelected: true,
	}

	anyExpanded, changes := false, false
	for i := sequence.Start; i <= sequence.End; i++ {
		expanded := self.simplified.expanded[commits[i].Hash()]
		anyExpanded = anyExpanded || expanded
		changes = changes || expanded != slices.Contains(plan.keep, i)
		plan.whollySelected = plan.whollySelected && selected(i)
	}
	return plan, anyExpanded && changes
}

// CanCollapseCursorSequence reports whether Left has something to do.
func (self *LocalCommitsViewModel) CanCollapseCursorSequence() bool {
	_, ok := self.planCollapse()
	return ok
}

// CollapseCursorSequence is Left: it collapses the whole sequence of the cursor's commit,
// except that selected commits of a partly selected sequence keep rows of their own.
func (self *LocalCommitsViewModel) CollapseCursorSequence() bool {
	plan, ok := self.planCollapse()
	if !ok {
		return false
	}

	// A sequence that the set and the run hold between them becomes a selected row, so a
	// run that ends inside it is widened to its end. That adds only commits of the set.
	// Otherwise the rows would be expanded again for being partly in the run.
	if plan.whollySelected && self.IsSelectingRange() {
		cursor, anchor, mode := self.GetSelectionRangeAndMode()
		start, end := self.GetSelectionRange()
		if start >= plan.sequence.Start && start <= plan.sequence.End {
			start = plan.sequence.Start
		}
		if end >= plan.sequence.Start && end <= plan.sequence.End {
			end = plan.sequence.End
		}
		if cursor > anchor {
			start, end = end, start
		}
		self.ListViewModel.SetSelectionRangeAndMode(start, end, mode)
	}

	commits := self.simplified.commits
	for i := plan.sequence.Start; i <= plan.sequence.End; i++ {
		delete(self.simplified.expanded, commits[i].Hash())
	}
	self.expandCommits(lo.Map(plan.keep, func(i int, _ int) string { return commits[i].Hash() }))
	return true
}

// carryExpandedOver keeps commits expanded when they are rewritten, as a reword rewrites
// those above it: an expanded commit that the new list lacks is replaced by the new
// commits that have its author timestamp. A timestamp can be shared by chance, which
// only expands more than needed. A hash without a replacement stays, since the list may
// only be leaving it out for a while.
func (self *LocalCommitsViewModel) carryExpandedOver(previous, commits []*models.Commit) {
	expanded := self.simplified.expanded
	if len(expanded) == 0 {
		return
	}

	present := make(map[string]bool, len(commits))
	for _, commit := range commits {
		present[commit.Hash()] = true
	}
	known := make(map[string]bool, len(previous))
	gone := map[int64][]string{}
	for _, commit := range previous {
		hash := commit.Hash()
		known[hash] = true
		if expanded[hash] && !present[hash] {
			gone[commit.UnixTimestamp] = append(gone[commit.UnixTimestamp], hash)
		}
	}
	if len(gone) == 0 {
		return
	}

	var replaced []int64
	for _, commit := range commits {
		if _, ok := gone[commit.UnixTimestamp]; ok && !known[commit.Hash()] {
			expanded[commit.Hash()] = true
			replaced = append(replaced, commit.UnixTimestamp)
		}
	}
	for _, timestamp := range replaced {
		for _, hash := range gone[timestamp] {
			delete(expanded, hash)
		}
	}
}

func commitHashes(commits []*models.Commit) []string {
	return lo.Map(commits, func(commit *models.Commit, _ int) string { return commit.Hash() })
}

// selectCommitExpanded puts the cursor on the commit at index, expanding its row.
func (self *LocalCommitsViewModel) selectCommitExpanded(index int) {
	// First the cursor, since a run that ends with the move joins the set
	self.SetSelection(index)
	self.expandRowAt(index)
}

// RestoreCursorByHash is SelectCommitByHash for putting the cursor back where it was when
// that was a collapsed row as a whole: the row that holds the commit stays collapsed.
func (self *LocalCommitsContext) RestoreCursorByHash(hash string) bool {
	index := indexOfCommitHash(self.GetCommits(), hash)
	if index < 0 {
		return false
	}
	self.SetSelection(index)
	return true
}

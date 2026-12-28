package context

import (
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
	// endRun is set when the set and the run hold the whole sequence between them
	endRun bool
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
	inSet := func(i int) bool { return self.multiSelect.hashes[commits[i].Hash()] }
	selected := func(i int) bool { return (i >= runStart && i <= runEnd) || inSet(i) }
	plan := collapsePlan{
		sequence: sequence,
		keep:     commitrows.IndexesToKeepExpanded(sequence, selected),
	}

	anyExpanded, changes, hasBoundary := false, false, false
	whollySelected, setHoldsSome := true, false
	kept := plan.keep // in order, like the walk
	previousExpanded := false
	for i := sequence.Start; i <= sequence.End; i++ {
		hash := commits[i].Hash()
		expanded := self.simplified.expanded[hash]
		keep := len(kept) > 0 && kept[0] == i
		if keep {
			kept = kept[1:]
		}
		anyExpanded = anyExpanded || expanded
		changes = changes || expanded != keep
		hasBoundary = hasBoundary ||
			(i > sequence.Start && !expanded && !previousExpanded && self.simplified.boundaries[hash])
		previousExpanded = expanded
		whollySelected = whollySelected && selected(i)
		setHoldsSome = setHoldsSome || inSet(i)
	}
	// A run that holds the whole sequence alone stays a run. With the set, the rows
	// could only be one selected row if the run joins it.
	plan.endRun = whollySelected && setHoldsSome && runStart <= sequence.End && runEnd >= sequence.Start
	return plan, hasBoundary || (anyExpanded && changes)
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

	// A sequence that the set and the run hold between them becomes one selected row,
	// which the set then holds
	if plan.endRun {
		self.endRun(self.ListViewModel)
	}

	commits := self.simplified.commits
	for i := plan.sequence.Start; i <= plan.sequence.End; i++ {
		delete(self.simplified.expanded, commits[i].Hash())
		delete(self.simplified.boundaries, commits[i].Hash())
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

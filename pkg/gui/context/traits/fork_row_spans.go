package traits

import "github.com/jesseduffield/lazygit/pkg/utils"

// Fork: a list can draw several adjacent items on one row, as the simplified commit
// graph does. The stored indexes stay item indexes, and any index inside a row is a
// valid one. Reads give the row's first item, a selection covers whole rows, and a
// step leaves the row the cursor is on. A range is stored by the outer ends of its
// rows, so that it still means the same items when the rows change. Lists without rows
// behave as upstream's.

// RowSpans tells which items share a row.
type RowSpans interface {
	// RowOf returns the first and last index of the row that holds index.
	RowOf(index int) (start, end int)
}

func (self *ListCursor) SetRowSpans(rowSpans RowSpans) {
	self.rowSpans = rowSpans
}

// RawSelectionRange is the selection as stored, without widening it to whole rows.
// Working out the rows needs it, as they can't depend on themselves.
func (self *ListCursor) RawSelectionRange() (int, int) {
	if self.IsSelectingRange() {
		return utils.SortRange(self.selectedIdx, self.rangeStartIdx)
	}

	return self.selectedIdx, self.selectedIdx
}

func (self *ListCursor) rowOf(index int) (int, int) {
	if self.rowSpans == nil || index < 0 {
		return index, index
	}

	return self.rowSpans.RowOf(index)
}

func (self *ListCursor) rowStart(index int) int {
	start, _ := self.rowOf(index)
	return start
}

func (self *ListCursor) rowEnd(index int) int {
	_, end := self.rowOf(index)
	return end
}

// coverWholeRows widens the stored range to the outer ends of the rows it touches.
func (self *ListCursor) coverWholeRows() {
	if self.rowSpans == nil || !self.IsSelectingRange() {
		return
	}

	// Both ends are read before either is stored: working out the rows looks at the range
	if self.selectedIdx <= self.rangeStartIdx {
		self.selectedIdx, self.rangeStartIdx = self.rowStart(self.selectedIdx), self.rowEnd(self.rangeStartIdx)
	} else {
		self.selectedIdx, self.rangeStartIdx = self.rowEnd(self.selectedIdx), self.rowStart(self.rangeStartIdx)
	}
}

// moveTarget returns the index that a step of change from the cursor's row goes to.
func (self *ListCursor) moveTarget(change int) int {
	start, end := self.rowOf(self.selectedIdx)
	target := start + change
	if change > 0 && target <= end {
		// The step would stay on the row, so go to the row below, if there is one
		if end+1 >= self.getLength() {
			return self.selectedIdx
		}
		return end + 1
	}

	return target
}

package context

import (
	"github.com/jesseduffield/lazygit/pkg/gui/commitrows"
	"github.com/samber/lo"
)

// Fork: a list can draw several adjacent model items on one row. The renderer then
// does its arithmetic with row indices, and converts at its edges: callers keep
// passing and getting model indices.

// rowSpace is a snapshot of a list's rows for converting between model and row
// indices. Without rows, the two are the same.
type rowSpace struct {
	rows        []commitrows.Span
	modelLength int
}

func (self *ListRenderer) rowSpace() rowSpace {
	result := rowSpace{modelLength: self.list.Len()}
	if self.getRows != nil {
		result.rows = self.getRows()
	}
	return result
}

// length is the number of lines that the model takes up.
func (self rowSpace) length() int {
	if self.rows == nil {
		return self.modelLength
	}
	return len(self.rows)
}

// rowIndex maps the index past the model's end to the one past the rows' end.
func (self rowSpace) rowIndex(modelIndex int) int {
	if self.rows == nil {
		return modelIndex
	}
	if modelIndex >= self.modelLength {
		return len(self.rows)
	}
	return commitrows.RowAt(self.rows, max(modelIndex, 0))
}

// modelIndex returns the first model index of a row.
func (self rowSpace) modelIndex(rowIndex int) int {
	if self.rows == nil {
		return rowIndex
	}
	if rowIndex >= len(self.rows) {
		return self.modelLength
	}
	return self.rows[rowIndex].Start
}

// collapsed reports whether the row of the item at modelIndex holds other items too.
func (self rowSpace) collapsed(modelIndex int) bool {
	if self.rows == nil || modelIndex < 0 || modelIndex >= self.modelLength {
		return false
	}
	row := self.rows[commitrows.RowAt(self.rows, modelIndex)]
	return row.Start < row.End
}

// items returns the non-model items with their positions as row indices.
func (self rowSpace) items(items []*NonModelItem) []*NonModelItem {
	if self.rows == nil {
		return items
	}
	return lo.Map(items, func(item *NonModelItem, _ int) *NonModelItem {
		result := *item
		result.Index = self.rowIndex(item.Index)
		return &result
	})
}

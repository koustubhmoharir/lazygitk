package traits

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// rows lists the first and last index of each row
type rows [][2]int

func (self rows) RowOf(index int) (int, int) {
	for _, row := range self {
		if index >= row[0] && index <= row[1] {
			return row[0], row[1]
		}
	}
	return index, index
}

// A list of ten items with a collapsed row at each end and one in the middle
var testRows = rows{{0, 2}, {3, 3}, {4, 6}, {7, 7}, {8, 9}}

func newRowCursor(index int) *ListCursor {
	cursor := NewListCursor(func() int { return 10 })
	cursor.SetRowSpans(testRows)
	cursor.SetSelection(index)
	return cursor
}

func selectionOf(cursor *ListCursor) [2]int {
	start, end := cursor.GetSelectionRange()
	return [2]int{start, end}
}

func TestRowCursorStepsBothWays(t *testing.T) {
	cursor := newRowCursor(0)

	for _, expected := range []int{3, 4, 7, 8, 8} {
		cursor.MoveSelectedLine(1)
		assert.Equal(t, expected, cursor.GetSelectedLineIdx())
	}
	for _, expected := range []int{7, 4, 3, 0, 0} {
		cursor.MoveSelectedLine(-1)
		assert.Equal(t, expected, cursor.GetSelectedLineIdx())
	}
}

func TestRowCursorPageSteps(t *testing.T) {
	for _, s := range []struct{ from, change, expected int }{
		{from: 0, change: 1, expected: 3},
		{from: 0, change: 2, expected: 3},
		{from: 0, change: 5, expected: 4},
		{from: 1, change: 2, expected: 3}, // a step counts from the start of the row
		{from: 0, change: 100, expected: 8},
		{from: 9, change: 100, expected: 8},
		{from: 9, change: -4, expected: 4},
		{from: 9, change: -100, expected: 0},
		{from: 5, change: 0, expected: 4},
	} {
		cursor := newRowCursor(s.from)
		cursor.MoveSelectedLine(s.change)
		assert.Equal(t, s.expected, cursor.GetSelectedLineIdx(), "from %d by %d", s.from, s.change)
	}
}

func TestRowCursorAloneOnARow(t *testing.T) {
	cursor := newRowCursor(5)

	assert.Equal(t, 4, cursor.GetSelectedLineIdx())
	assert.Equal(t, [2]int{4, 6}, selectionOf(cursor))
	assert.True(t, cursor.AreMultipleItemsSelected())
	assert.False(t, cursor.IsSelectingRange())
	selected, anchor, _ := cursor.GetSelectionRangeAndMode()
	assert.Equal(t, []int{4, 4}, []int{selected, anchor})

	cursor.SetSelection(3)
	assert.False(t, cursor.AreMultipleItemsSelected())
}

func TestRowCursorShiftRanges(t *testing.T) {
	cursor := newRowCursor(3)
	cursor.ExpandNonStickyRange(1)
	assert.Equal(t, [2]int{3, 6}, selectionOf(cursor))
	cursor.ExpandNonStickyRange(1)
	assert.Equal(t, [2]int{3, 7}, selectionOf(cursor))

	cursor = newRowCursor(7)
	cursor.ExpandNonStickyRange(-1)
	assert.Equal(t, [2]int{4, 7}, selectionOf(cursor))
	cursor.ExpandNonStickyRange(-1)
	cursor.ExpandNonStickyRange(-1)
	assert.Equal(t, [2]int{0, 7}, selectionOf(cursor))
}

// A range that starts inside a row covers the whole of it, in either direction
func TestRowCursorRangeFromInsideARow(t *testing.T) {
	cursor := newRowCursor(5)
	cursor.ExpandNonStickyRange(1)
	assert.Equal(t, 7, cursor.GetSelectedLineIdx())
	assert.Equal(t, [2]int{4, 7}, selectionOf(cursor))
	anchor, _ := cursor.GetRangeStartIdx()
	assert.Equal(t, 4, anchor)
	start, end := cursor.RawSelectionRange()
	assert.Equal(t, []int{4, 7}, []int{start, end}, "stored by the outer ends of its rows")

	cursor = newRowCursor(5)
	cursor.ExpandNonStickyRange(-1)
	assert.Equal(t, [2]int{3, 6}, selectionOf(cursor))

	cursor.CollapseRangeSelectionToTop()
	assert.Equal(t, 3, cursor.GetSelectedLineIdx())
}

func TestCursorWithoutRows(t *testing.T) {
	cursor := NewListCursor(func() int { return 10 })
	cursor.SetSelection(5)

	cursor.MoveSelectedLine(1)
	assert.Equal(t, [2]int{6, 6}, selectionOf(cursor))
	assert.False(t, cursor.AreMultipleItemsSelected())
	cursor.MoveSelectedLine(100)
	assert.Equal(t, 9, cursor.GetSelectedLineIdx())
	cursor.ExpandNonStickyRange(-2)
	assert.Equal(t, [2]int{7, 9}, selectionOf(cursor))
}

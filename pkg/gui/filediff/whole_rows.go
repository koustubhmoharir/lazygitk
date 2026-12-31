package filediff

import "sort"

// WholeRows are the rows that BuildRows gives for the whole file, each worked out when it is asked for. The
// editor lays the whole file out again for every key, and shows a screenful of it.
type WholeRows struct {
	blocks     []Block
	sideBySide bool
	// first is the first row of each block, and ends with the number of rows.
	first []int
}

// NewWholeRows returns the rows of the blocks, of which the old side has oldLen lines in all.
func NewWholeRows(blocks []Block, oldLen int, sideBySide bool) WholeRows {
	w := WholeRows{blocks: blocks, sideBySide: sideBySide, first: make([]int, len(blocks)+1)}
	row, oldPos := 0, 0
	for i, blk := range blocks {
		row += blk.OldStart - oldPos
		w.first[i] = row
		row += w.height(blk)
		oldPos = blk.OldEnd
	}
	w.first[len(blocks)] = row + oldLen - oldPos
	return w
}

// height returns the number of rows of a block.
func (w WholeRows) height(blk Block) int {
	oldLines, newLines := blk.OldEnd-blk.OldStart, blk.NewEnd-blk.NewStart
	if w.sideBySide {
		return max(oldLines, newLines)
	}
	return oldLines + newLines
}

// Count returns the number of rows.
func (w WholeRows) Count() int {
	return w.first[len(w.blocks)]
}

// Row returns row r.
func (w WholeRows) Row(r int) Row {
	k := sort.Search(len(w.blocks), func(k int) bool { return w.first[k] > r }) - 1
	if k < 0 {
		return contextRow(r, r)
	}
	blk := w.blocks[k]
	i := r - w.first[k]
	if after := i - w.height(blk); after >= 0 {
		return contextRow(blk.OldEnd+after, blk.NewEnd+after)
	}
	if w.sideBySide {
		return Row{Kind: RowChange, Old: nthLine(blk.OldStart, blk.OldEnd, i), New: nthLine(blk.NewStart, blk.NewEnd, i)}
	}
	oldLines := blk.OldEnd - blk.OldStart
	if i < oldLines {
		return Row{Kind: RowChange, Old: blk.OldStart + i, New: -1}
	}
	return Row{Kind: RowChange, Old: -1, New: blk.NewStart + i - oldLines}
}

// RowOf returns the row that shows line i of a side.
func (w WholeRows) RowOf(side Side, i int) int {
	k := sort.Search(len(w.blocks), func(k int) bool {
		start, _ := targetRange(w.blocks[k], side)
		return start > i
	}) - 1
	if k < 0 {
		return i
	}
	blk := w.blocks[k]
	start, end := targetRange(blk, side)
	if i >= end {
		return w.first[k] + w.height(blk) + i - end
	}
	if !w.sideBySide && side == SideNew {
		return w.first[k] + blk.OldEnd - blk.OldStart + i - start
	}
	return w.first[k] + i - start
}

package filediff

// RowKind says what a Row shows.
type RowKind int

const (
	// RowContext is a line that matches on both sides.
	RowContext RowKind = iota
	// RowChange is a line that differs: an old line that was removed, a new line that was
	// added, or a pair of them shown side by side.
	RowChange
	// RowFold stands for the lines hidden between the blocks that are shown.
	RowFold
)

// WholeFile is the RowOptions.Context value that shows every line, with no folding.
const WholeFile = -1

// RowOptions says how BuildRows lays out the diff.
type RowOptions struct {
	// SideBySide pairs each block's old lines with its new lines by position. Otherwise the
	// old lines of a block come first, then its new lines.
	SideBySide bool
	// Context is how many matching lines are shown next to each block. Lines further away
	// fold into a RowFold. WholeFile, or any negative value, shows every line.
	Context int
}

// Row is one row of a diff view.
type Row struct {
	Kind RowKind
	// Old is the index of the old line shown on the row, or -1 when the old side has no
	// line there. It is -1 for a RowFold.
	Old int
	// New is the index of the new line shown on the row, or -1 when the new side has no
	// line there. It is -1 for a RowFold.
	New int
	// Hidden is the lines a RowFold stands for: old lines [OldStart, OldEnd) and new lines
	// [NewStart, NewEnd). It is zero for other rows.
	Hidden Block
}

// BuildRows lays out the diff of two files, of oldLen and newLen lines, from the blocks that
// differ between them. The rows show every line of both files, except the lines that
// folding hides. An empty file has no rows.
func BuildRows(blocks []Block, oldLen, newLen int, opts RowOptions) []Row {
	var rows []Row
	oldPos, newPos := 0, 0
	for i, blk := range blocks {
		rows = appendGap(rows, oldPos, newPos, blk.OldStart-oldPos, i > 0, true, opts)
		rows = appendBlockRows(rows, blk, opts.SideBySide)
		oldPos, newPos = blk.OldEnd, blk.NewEnd
	}
	return appendGap(rows, oldPos, newPos, oldLen-oldPos, len(blocks) > 0, false, opts)
}

// appendGap adds the rows for the length matching lines that start at oldStart and newStart.
// hasBefore and hasAfter say whether a block lies just before or just after them, since
// context is shown only next to a block. The lines that folding hides become one RowFold.
func appendGap(rows []Row, oldStart, newStart, length int, hasBefore, hasAfter bool, opts RowOptions) []Row {
	if length == 0 {
		return rows
	}
	head, tail := gapContext(length, hasBefore, hasAfter, opts.Context)
	hidden := length - head - tail
	// A fold of one line saves no space, so that line is shown instead.
	if hidden == 1 {
		head++
		hidden = 0
	}
	for i := range head {
		rows = append(rows, contextRow(oldStart+i, newStart+i))
	}
	if hidden > 0 {
		hiddenOld := oldStart + head
		hiddenNew := newStart + head
		rows = append(rows, Row{
			Kind:   RowFold,
			Old:    -1,
			New:    -1,
			Hidden: Block{hiddenOld, hiddenOld + hidden, hiddenNew, hiddenNew + hidden},
		})
	}
	for i := length - tail; i < length; i++ {
		rows = append(rows, contextRow(oldStart+i, newStart+i))
	}
	return rows
}

// gapContext returns how many lines of a gap of the given length are shown before its fold
// (head) and after it (tail). Only the lines next to a block are shown: the head lines
// follow a block, and the tail lines come before one.
func gapContext(length int, hasBefore, hasAfter bool, context int) (head, tail int) {
	if context < 0 {
		return length, 0
	}
	if hasBefore {
		head = min(context, length)
	}
	if hasAfter {
		tail = min(context, length-head)
	}
	return head, tail
}

// contextRow returns the row for a line that matches on both sides.
func contextRow(oldIndex, newIndex int) Row {
	return Row{Kind: RowContext, Old: oldIndex, New: newIndex}
}

// appendBlockRows adds the rows for the lines of a block. Side by side, the old and new lines
// share rows by position, and the longer side's remaining lines get rows of their own.
func appendBlockRows(rows []Row, blk Block, sideBySide bool) []Row {
	if !sideBySide {
		for i := blk.OldStart; i < blk.OldEnd; i++ {
			rows = append(rows, Row{Kind: RowChange, Old: i, New: -1})
		}
		for j := blk.NewStart; j < blk.NewEnd; j++ {
			rows = append(rows, Row{Kind: RowChange, Old: -1, New: j})
		}
		return rows
	}
	count := max(blk.OldEnd-blk.OldStart, blk.NewEnd-blk.NewStart)
	for k := range count {
		rows = append(rows, Row{
			Kind: RowChange,
			Old:  nthLine(blk.OldStart, blk.OldEnd, k),
			New:  nthLine(blk.NewStart, blk.NewEnd, k),
		})
	}
	return rows
}

// nthLine returns the k-th line of [start, end), or -1 when there is no such line.
func nthLine(start, end, k int) int {
	if start+k < end {
		return start + k
	}
	return -1
}

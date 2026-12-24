package gocui

// Fork: line blocks mark the selected lines of a list by drawing some of their columns in
// reverse video: the background takes the text's color, and the text the background's. A
// block takes no space, so nothing moves when it appears.

// SetLineBlocks sets the lines of the content that have a block, and the display columns
// of the content that the block covers, up to but not including columns.End. lines is
// indexed by line of the content; nil removes the blocks. On a line that the view wrapped,
// the block is on the first segment only. The view keeps lines, so the caller must not
// change it afterwards.
func (v *View) SetLineBlocks(lines []bool, columns ColumnRange) {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	v.lineBlocks = lines
	v.lineBlockColumns = columns
}

// HasLineBlock reports whether the given line of the content has a block (see
// SetLineBlocks), even one that covers no columns.
func (v *View) HasLineBlock(line int) bool {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	return v.hasLineBlock(line)
}

// LineBlockTexts returns the text of the lines of the content that have a block, in the
// order they appear.
func (v *View) LineBlockTexts() []string {
	v.writeMutex.Lock()
	defer v.writeMutex.Unlock()

	var texts []string
	for i, line := range v.buf.lines {
		if v.hasLineBlock(i) {
			texts = append(texts, line.cells.String())
		}
	}
	return texts
}

// hasLineBlock is HasLineBlock for a caller that holds writeMutex.
func (v *View) hasLineBlock(line int) bool {
	return line >= 0 && line < len(v.lineBlocks) && v.lineBlocks[line]
}

// lineBlockAttr returns the attribute that a line block adds to the foreground of the cell
// at column x of vline's content, width columns wide. Only call this with a lock on
// writeMutex.
func (v *View) lineBlockAttr(vline viewLine, x, width int) Attribute {
	if vline.linesX != 0 || !v.hasLineBlock(vline.linesY) ||
		x >= v.lineBlockColumns.End || x+width <= v.lineBlockColumns.Start {
		return AttrNone
	}
	return AttrReverse
}

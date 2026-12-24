package gocui

import "math"

// Fork: line blocks mark the selected lines of a list by drawing some of their columns as a
// block: the background takes the text's color, and the text black or white, whichever
// contrasts better with it. The colors don't depend on the highlight, so a block reads the
// same on the cursor's line as elsewhere. A block takes no space, so nothing moves when it
// appears.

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

// inLineBlock reports whether the cell at column x of vline's content, width columns wide,
// is part of a line block. Only call this with a lock on writeMutex.
func (v *View) inLineBlock(vline viewLine, x, width int) bool {
	return vline.linesX == 0 && v.hasLineBlock(vline.linesY) &&
		x < v.lineBlockColumns.End && x+width > v.lineBlockColumns.Start
}

// lineBlockColors returns the colors of a cell of a line block, given those that it has
// without the block. The text's color becomes the background, and the text is black or
// white. A cell whose text has the terminal's default color, whose RGB value is unknown, is
// drawn in reverse video instead. Either way the style bits are kept, except for dim.
func lineBlockColors(fgColor, bgColor Attribute, outputMode OutputMode) (Attribute, Attribute) {
	styleBits := (fgColor | bgColor) & AttrStyleBits &^ (AttrDim | AttrReverse)

	textColor := getTcellColor(fgColor, outputMode)
	if textColor.Hex() < 0 {
		return fgColor&AttrColorBits | styleBits | AttrReverse, bgColor & AttrColorBits
	}

	return blackOrWhiteOn(textColor.Hex()) | styleBits, fgColor & AttrColorBits
}

// blackOrWhiteOn returns black or white, whichever has the higher WCAG contrast ratio
// against the background with the RGB value rgb (0xRRGGBB). A tie goes to black.
func blackOrWhiteOn(rgb int32) Attribute {
	linear := func(component int32) float64 {
		c := float64(component&0xff) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	luminance := 0.2126*linear(rgb>>16) + 0.7152*linear(rgb>>8) + 0.0722*linear(rgb)

	contrastWithBlack := (luminance + 0.05) / 0.05
	contrastWithWhite := 1.05 / (luminance + 0.05)
	if contrastWithBlack >= contrastWithWhite {
		return NewRGBColor(0, 0, 0)
	}
	return NewRGBColor(255, 255, 255)
}

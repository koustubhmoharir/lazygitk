package filediff

// Fork: finds the line of an older version that a line of a newer one corresponds to, from the
// blocks that differ between them (see Matcher). The blame view uses it to blame a line again from
// before the commit that changed it.

// OldLineFor returns the index of the old line that corresponds to the new line at index newLine,
// given the blocks that differ between the two versions and the number of old lines. A line that
// matches is the old line it matches. A line that changed is the line at the same place in the old
// side of its block. That line may lie past the end of the block, so the result is kept within the
// old file. ok is false when the old version has no lines to correspond to.
func OldLineFor(blocks []Block, newLine int, oldLen int) (oldLine int, ok bool) {
	if oldLen == 0 {
		return 0, false
	}
	// The lines that the blocks before newLine add or remove shift the position of a matching
	// line, so it is found by its offset from the start of the file.
	shift := 0
	for _, blk := range blocks {
		if newLine < blk.NewStart {
			break
		}
		if newLine < blk.NewEnd {
			return clampLine(blk.OldStart+(newLine-blk.NewStart), oldLen), true
		}
		shift += (blk.OldEnd - blk.OldStart) - (blk.NewEnd - blk.NewStart)
	}
	return clampLine(newLine+shift, oldLen), true
}

// clampLine keeps a line index within a file of n lines.
func clampLine(line int, n int) int {
	return min(max(line, 0), n-1)
}

// NewLineFor returns the index of the new line that corresponds to the old line at index oldLine, given
// the blocks that differ between the two versions and the number of new lines. It is OldLineFor the
// other way round: a line that changed is the line at the same place in the new side of its block.
// ok is false when the new version has no lines to correspond to.
func NewLineFor(blocks []Block, oldLine int, newLen int) (newLine int, ok bool) {
	if newLen == 0 {
		return 0, false
	}
	shift := 0
	for _, blk := range blocks {
		if oldLine < blk.OldStart {
			break
		}
		if oldLine < blk.OldEnd {
			return clampLine(blk.NewStart+(oldLine-blk.OldStart), newLen), true
		}
		shift += (blk.NewEnd - blk.NewStart) - (blk.OldEnd - blk.OldStart)
	}
	return clampLine(oldLine+shift, newLen), true
}

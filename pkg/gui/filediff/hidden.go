package filediff

// HiddenBlocks returns the staged blocks that a comparison of the working file with the same
// committed lines doesn't show. staged holds the changes from the committed lines to the index,
// and working the changes from the same committed lines to the file on disk. A staged block is
// hidden when no working block overlaps or touches its committed lines: the working file has
// those lines as they were committed, so the comparison shows no change there.
func HiddenBlocks(staged, working []Block) []Block {
	var hidden []Block
	for _, s := range staged {
		if !touchesAnyBlock(s, working) {
			hidden = append(hidden, s)
		}
	}
	return hidden
}

// touchesAnyBlock reports whether a block of the working changes overlaps or touches the
// committed lines of the staged block. Both ranges are half-open, so a block that ends where
// another starts touches it, and so does an insertion at the edge of a range.
func touchesAnyBlock(staged Block, working []Block) bool {
	for _, w := range working {
		if w.OldStart <= staged.OldEnd && staged.OldStart <= w.OldEnd {
			return true
		}
	}
	return false
}

package filediff

// Block is a run of lines that differ between the two versions of a file. The ranges are
// 0-based and half-open: old lines [OldStart, OldEnd) are replaced by new lines
// [NewStart, NewEnd). One side may be empty, for a pure insertion or deletion.
type Block struct {
	OldStart, OldEnd int
	NewStart, NewEnd int
}

// oldRange returns the block's range of old lines.
func (b Block) oldRange() (start, end int) {
	return b.OldStart, b.OldEnd
}

// newRange returns the block's range of new lines.
func (b Block) newRange() (start, end int) {
	return b.NewStart, b.NewEnd
}

// Matcher finds the blocks that differ between two versions of a file. The result is
// ordered, each block is non-empty, and consecutive blocks are separated by at least one
// line that matches. Matchers are replaceable, so that a syntax-aware one can be added.
type Matcher interface {
	// Match returns the blocks of oldLines and newLines that differ.
	Match(oldLines, newLines []Line) []Block
}

// LineMatcher is the Matcher that compares lines as they are, with Myers' algorithm.
// Two lines match only when both their text and their ending are equal.
type LineMatcher struct{}

// Match returns the blocks of oldLines and newLines that differ. The result is not always
// minimal: a region that would take too many edits to compare is reported as one block.
func (LineMatcher) Match(oldLines, newLines []Line) []Block {
	oldIDs, newIDs := internPair(oldLines, newLines)
	return diffSequences(oldIDs, newIDs)
}

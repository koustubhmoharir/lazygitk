package filediff

import (
	"strings"
	"unicode"
)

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

// LineMatcher is the Matcher that compares lines with Myers' algorithm. Two lines match
// only when both their text and their ending are equal.
type LineMatcher struct {
	// IgnoreWhitespace compares the lines with all their whitespace removed, as git's
	// --ignore-all-space does. Git then also ignores the line ending, so a CRLF and an LF
	// match, and so does a last line with no newline and one with it: the endings are not
	// compared at all.
	IgnoreWhitespace bool
}

// Match returns the blocks of oldLines and newLines that differ. The result is not always
// minimal: a region that would take too many edits to compare is cut into smaller ones first.
func (m LineMatcher) Match(oldLines, newLines []Line) []Block {
	if m.IgnoreWhitespace {
		oldLines, newLines = withoutWhitespace(oldLines), withoutWhitespace(newLines)
	}
	oldIDs, newIDs := internPair(oldLines, newLines)
	return diffSequences(oldIDs, newIDs)
}

// withoutWhitespace returns the lines as they are compared when whitespace is ignored: each
// text with its whitespace removed, and no ending. The positions of the lines are unchanged,
// so the blocks found for the copies apply to the originals.
func withoutWhitespace(lines []Line) []Line {
	stripped := make([]Line, len(lines))
	for i, line := range lines {
		stripped[i] = Line{Text: strings.Map(dropWhitespace, line.Text)}
	}
	return stripped
}

// dropWhitespace returns r, or -1 to remove it when it is a whitespace character.
func dropWhitespace(r rune) rune {
	if unicode.IsSpace(r) {
		return -1
	}
	return r
}

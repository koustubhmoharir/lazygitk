package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOldLineFor(t *testing.T) {
	type scenario struct {
		name    string
		blocks  []Block
		newLine int
		oldLen  int
		want    int
		wantOK  bool
	}

	scenarios := []scenario{
		{
			name:    "no blocks: every line is the same line",
			blocks:  nil,
			newLine: 2,
			oldLen:  5,
			want:    2,
			wantOK:  true,
		},
		{
			name:    "a matching line before a changed line is the same line",
			blocks:  []Block{{OldStart: 3, OldEnd: 4, NewStart: 3, NewEnd: 4}},
			newLine: 1,
			oldLen:  5,
			want:    1,
			wantOK:  true,
		},
		{
			name:    "a matching line after a changed line of the same length is the same line",
			blocks:  []Block{{OldStart: 3, OldEnd: 4, NewStart: 3, NewEnd: 4}},
			newLine: 5,
			oldLen:  6,
			want:    5,
			wantOK:  true,
		},
		{
			name:    "a matching line after inserted lines is the line it matches",
			blocks:  []Block{{OldStart: 2, OldEnd: 2, NewStart: 2, NewEnd: 4}},
			newLine: 4,
			oldLen:  4,
			want:    2,
			wantOK:  true,
		},
		{
			name:    "a matching line after deleted lines is the line it matches",
			blocks:  []Block{{OldStart: 1, OldEnd: 3, NewStart: 1, NewEnd: 1}},
			newLine: 1,
			oldLen:  5,
			want:    3,
			wantOK:  true,
		},
		{
			name:    "a matching line after several blocks adds up their shifts",
			blocks:  []Block{{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 3}, {OldStart: 4, OldEnd: 6, NewStart: 5, NewEnd: 5}},
			newLine: 6,
			oldLen:  8,
			want:    7,
			wantOK:  true,
		},
		{
			name:    "a matching line just after a block that deletes lines before it is found there",
			blocks:  []Block{{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 0}},
			newLine: 0,
			oldLen:  4,
			want:    2,
			wantOK:  true,
		},
		{
			name:    "a changed line is the line at the same place in the old side of its block",
			blocks:  []Block{{OldStart: 2, OldEnd: 4, NewStart: 2, NewEnd: 3}},
			newLine: 2,
			oldLen:  6,
			want:    2,
			wantOK:  true,
		},
		{
			name:    "a changed line lower in its block is further down the old side",
			blocks:  []Block{{OldStart: 2, OldEnd: 5, NewStart: 2, NewEnd: 6}},
			newLine: 4,
			oldLen:  8,
			want:    4,
			wantOK:  true,
		},
		{
			name:    "a changed line that is added past the old side is clamped to the file",
			blocks:  []Block{{OldStart: 3, OldEnd: 3, NewStart: 3, NewEnd: 6}},
			newLine: 5,
			oldLen:  4,
			want:    3,
			wantOK:  true,
		},
		{
			name:    "a changed line in a block of one old line that is the last line of the file",
			blocks:  []Block{{OldStart: 2, OldEnd: 3, NewStart: 2, NewEnd: 5}},
			newLine: 4,
			oldLen:  3,
			want:    2,
			wantOK:  true,
		},
		{
			name:    "an old version with no lines has nothing to correspond to",
			blocks:  []Block{{OldStart: 0, OldEnd: 0, NewStart: 0, NewEnd: 2}},
			newLine: 1,
			oldLen:  0,
			want:    0,
			wantOK:  false,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			got, ok := OldLineFor(s.blocks, s.newLine, s.oldLen)
			assert.Equal(t, s.wantOK, ok)
			if s.wantOK {
				assert.Equal(t, s.want, got)
			}
		})
	}
}

func TestOldLineForAgreesWithTheMatcher(t *testing.T) {
	oldLines := SplitLines("a\nb\nc\nd\ne\n")
	newLines := SplitLines("a\nx\nc\nnew\nd\ne\n")
	blocks := LineMatcher{}.Match(oldLines, newLines)

	// A line that matches keeps its place in the other version, and a changed line is found
	// from its own block.
	assert.Equal(t, 0, mustOldLine(t, blocks, 0, len(oldLines)))
	assert.Equal(t, 2, mustOldLine(t, blocks, 2, len(oldLines)))
	assert.Equal(t, 3, mustOldLine(t, blocks, 4, len(oldLines)))
	assert.Equal(t, 4, mustOldLine(t, blocks, 5, len(oldLines)))
	assert.Equal(t, 1, mustOldLine(t, blocks, 1, len(oldLines)), "x replaced b at the same place")
}

// mustOldLine returns OldLineFor for a version that has lines, failing the test when it has none.
func mustOldLine(t *testing.T, blocks []Block, newLine int, oldLen int) int {
	t.Helper()
	line, ok := OldLineFor(blocks, newLine, oldLen)
	if !ok {
		t.Fatalf("no old line for new line %d", newLine)
	}
	return line
}

func TestNewLineForIsTheOldLineForTheOtherWayRound(t *testing.T) {
	// Lines 0-1 of the old side are replaced by one new line, and the old line 3 follows the new line 2.
	blocks := []Block{{OldStart: 0, OldEnd: 2, NewStart: 0, NewEnd: 1}}
	newLine, ok := NewLineFor(blocks, 0, 4)
	assert.True(t, ok)
	assert.Equal(t, 0, newLine, "a changed old line is the line at its place in the new side's block")

	newLine, _ = NewLineFor(blocks, 3, 4)
	assert.Equal(t, 2, newLine, "a line after the block is the same line, shifted by the block's change")

	// The new line of a line after the block maps back to the old line it came from.
	oldLine, _ := OldLineFor(blocks, newLine, 5)
	assert.Equal(t, 3, oldLine)

	_, ok = NewLineFor(nil, 0, 0)
	assert.False(t, ok, "a new side with no lines has no line to correspond to")
}

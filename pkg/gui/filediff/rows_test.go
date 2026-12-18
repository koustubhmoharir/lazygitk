package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildRows(t *testing.T) {
	change := func(old, new int) Row { return Row{Kind: RowChange, Old: old, New: new} }
	context := func(old, new int) Row { return Row{Kind: RowContext, Old: old, New: new} }
	fold := func(oldStart, oldEnd, newStart, newEnd int) Row {
		return Row{Kind: RowFold, Old: -1, New: -1, Hidden: Block{oldStart, oldEnd, newStart, newEnd}}
	}

	tests := []struct {
		name    string
		blocks  []Block
		oldLen  int
		newLen  int
		opts    RowOptions
		wantRow []Row
	}{
		{
			name:    "empty file has no rows",
			blocks:  nil,
			oldLen:  0,
			newLen:  0,
			opts:    RowOptions{Context: 1},
			wantRow: nil,
		},
		{
			name:   "no blocks, whole file",
			blocks: nil,
			oldLen: 3,
			newLen: 3,
			opts:   RowOptions{Context: WholeFile},
			wantRow: []Row{
				context(0, 0), context(1, 1), context(2, 2),
			},
		},
		{
			name:    "no blocks folds everything into one row",
			blocks:  nil,
			oldLen:  3,
			newLen:  3,
			opts:    RowOptions{Context: 1},
			wantRow: []Row{fold(0, 3, 0, 3)},
		},
		{
			name:   "inline, whole file shows every line",
			blocks: []Block{{1, 2, 1, 3}},
			oldLen: 3,
			newLen: 4,
			opts:   RowOptions{Context: WholeFile},
			wantRow: []Row{
				context(0, 0), change(1, -1), change(-1, 1), change(-1, 2), context(2, 3),
			},
		},
		{
			name:   "side by side, the longer side's extra lines get their own rows",
			blocks: []Block{{0, 1, 0, 3}},
			oldLen: 1,
			newLen: 3,
			opts:   RowOptions{SideBySide: true, Context: WholeFile},
			wantRow: []Row{
				change(0, 0), change(-1, 1), change(-1, 2),
			},
		},
		{
			name:   "side by side, the new side is the shorter one",
			blocks: []Block{{0, 3, 0, 1}},
			oldLen: 3,
			newLen: 1,
			opts:   RowOptions{SideBySide: true, Context: WholeFile},
			wantRow: []Row{
				change(0, 0), change(1, -1), change(2, -1),
			},
		},
		{
			name:   "context zero folds lines before and after a block",
			blocks: []Block{{2, 3, 2, 3}},
			oldLen: 5,
			newLen: 5,
			opts:   RowOptions{Context: 0},
			wantRow: []Row{
				fold(0, 2, 0, 2),
				change(2, -1), change(-1, 2),
				fold(3, 5, 3, 5),
			},
		},
		{
			name:   "a gap of one line is shown, not folded",
			blocks: []Block{{1, 2, 1, 2}},
			oldLen: 3,
			newLen: 3,
			opts:   RowOptions{Context: 0},
			wantRow: []Row{
				context(0, 0),
				change(1, -1), change(-1, 1),
				context(2, 2),
			},
		},
		{
			name:   "context one keeps one line either side of a block and folds the rest",
			blocks: []Block{{0, 1, 0, 1}, {6, 7, 6, 7}},
			oldLen: 7,
			newLen: 7,
			opts:   RowOptions{Context: 1},
			wantRow: []Row{
				change(0, -1), change(-1, 0),
				context(1, 1), fold(2, 5, 2, 5), context(5, 5),
				change(6, -1), change(-1, 6),
			},
		},
		{
			name:   "two blocks with a long gap fold the gap, keeping two lines either side",
			blocks: []Block{{1, 2, 1, 2}, {20, 21, 20, 21}},
			oldLen: 25,
			newLen: 25,
			opts:   RowOptions{Context: 2},
			wantRow: []Row{
				context(0, 0),
				change(1, -1), change(-1, 1),
				context(2, 2), context(3, 3), fold(4, 18, 4, 18), context(18, 18), context(19, 19),
				change(20, -1), change(-1, 20),
				context(21, 21), context(22, 22), fold(23, 25, 23, 25),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := BuildRows(tt.blocks, tt.oldLen, tt.newLen, tt.opts)
			assert.Equal(t, tt.wantRow, rows)
		})
	}
}

package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormaliseBlocks(t *testing.T) {
	tests := []struct {
		name   string
		blocks []Block
		a, b   []int
		want   []Block
	}{
		{
			name:   "touching blocks merge",
			blocks: []Block{{0, 1, 0, 1}, {1, 1, 1, 2}},
			a:      []int{5, 6},
			b:      []int{7, 8, 6},
			want:   []Block{{0, 1, 0, 2}},
		},
		{
			// The insertion of 1 slides down twice, until it touches the replacement of 3.
			name:   "a slide that reaches the next block merges with it",
			blocks: []Block{{1, 1, 1, 2}, {3, 4, 4, 5}},
			a:      []int{0, 1, 1, 3},
			b:      []int{0, 1, 1, 1, 9},
			want:   []Block{{3, 4, 3, 5}},
		},
		{
			name:   "a block that is neither a pure insertion nor a deletion does not slide",
			blocks: []Block{{0, 1, 0, 2}},
			a:      []int{1, 1},
			b:      []int{1, 1, 1},
			want:   []Block{{0, 1, 0, 2}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, normaliseBlocks(tt.blocks, tt.a, tt.b))
		})
	}
}

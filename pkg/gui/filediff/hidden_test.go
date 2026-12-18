package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHiddenBlocks(t *testing.T) {
	tests := []struct {
		name    string
		staged  []Block
		working []Block
		want    []Block
	}{
		{
			name:    "no staged changes hide nothing",
			staged:  nil,
			working: []Block{{1, 2, 1, 2}},
			want:    nil,
		},
		{
			name:    "a staged change the working file has undone is hidden",
			staged:  []Block{{2, 3, 2, 3}},
			working: nil,
			want:    []Block{{2, 3, 2, 3}},
		},
		{
			name:    "a staged change that a working change overlaps is shown",
			staged:  []Block{{2, 5, 2, 4}},
			working: []Block{{4, 6, 4, 5}},
			want:    nil,
		},
		{
			name:    "a working change that only touches a staged change at its end shows it",
			staged:  []Block{{2, 4, 2, 3}},
			working: []Block{{4, 5, 4, 5}},
			want:    nil,
		},
		{
			name:    "a working change right before a staged change shows it when they touch",
			staged:  []Block{{4, 5, 4, 6}},
			working: []Block{{2, 4, 2, 3}},
			want:    nil,
		},
		{
			name:    "a working change clear of a staged one hides it",
			staged:  []Block{{1, 2, 1, 2}, {6, 7, 6, 8}},
			working: []Block{{3, 4, 3, 4}},
			want:    []Block{{1, 2, 1, 2}, {6, 7, 6, 8}},
		},
		{
			name:    "a staged insertion inside a working change is shown",
			staged:  []Block{{3, 3, 3, 4}},
			working: []Block{{2, 5, 2, 2}},
			want:    nil,
		},
		{
			name:    "a staged insertion away from every working change is hidden",
			staged:  []Block{{3, 3, 3, 4}},
			working: []Block{{6, 7, 6, 7}},
			want:    []Block{{3, 3, 3, 4}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, HiddenBlocks(tt.staged, tt.working))
		})
	}
}

package blame

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClampView(t *testing.T) {
	type want struct{ cursor, origin int }
	tests := []struct {
		name                          string
		cursor, origin, lines, height int
		want                          want
	}{
		{"inside the text and the view", 3, 0, 20, 10, want{3, 0}},
		{"cursor past the end of a shorter file", 25, 15, 20, 10, want{19, 10}},
		{"cursor at the last line of a file that became shorter", 19, 0, 12, 10, want{11, 2}},
		{"negative cursor", -4, 0, 20, 10, want{0, 0}},
		{"origin past the end", 5, 30, 20, 10, want{5, 5}},
		{"negative origin", 5, -2, 20, 10, want{5, 0}},
		{"cursor above a scrolled origin is shown", 2, 8, 20, 10, want{2, 2}},
		{"cursor below the view is shown", 15, 0, 20, 10, want{15, 6}},
		{"the view is taller than the text", 4, 3, 5, 40, want{4, 0}},
		{"empty text", 3, 2, 0, 10, want{0, 0}},
		{"view with no height", 3, 2, 20, 0, want{3, 3}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cursor, origin := ClampView(test.cursor, test.origin, test.lines, test.height)
			assert.Equal(t, test.want.cursor, cursor)
			assert.Equal(t, test.want.origin, origin)
		})
	}
}

func TestClampLine(t *testing.T) {
	assert.Equal(t, 0, ClampLine(-3, 20))
	assert.Equal(t, 7, ClampLine(7, 20))
	assert.Equal(t, 19, ClampLine(25, 20))
	assert.Equal(t, 0, ClampLine(4, 0))
}

func TestCurrent(t *testing.T) {
	assert.True(t, Current("blame\x00a", "blame\x00a"))
	assert.False(t, Current("blame\x00a", "blame\x00b"))
	assert.False(t, Current("", "blame\x00b"))
}

func TestDrawnPosition(t *testing.T) {
	// A new blame is at its frame's cursor, centred when the frame has no scroll.
	cursor, origin := DrawnPosition(false, 7, -1, 0, 0, 40, 10)
	assert.Equal(t, 7, cursor)
	assert.Equal(t, 2, origin)

	// A reload keeps the line the user moved to while the blame was loading, not the frame's.
	cursor, origin = DrawnPosition(true, 7, -1, 15, 12, 40, 10)
	assert.Equal(t, 15, cursor)
	assert.Equal(t, 12, origin)

	// A reload of a file that became shorter keeps the cursor on a line it still has.
	cursor, origin = DrawnPosition(true, 0, 0, 30, 25, 20, 10)
	assert.Equal(t, 19, cursor)
	assert.Equal(t, 10, origin)
}

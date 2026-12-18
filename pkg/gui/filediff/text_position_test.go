package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClusterEndFollowsGraphemes(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{name: "ascii", text: "ab", want: []string{"a", "b"}},
		{name: "combining mark joins its letter", text: "e\u0301x", want: []string{"e\u0301", "x"}},
		{name: "wide character", text: "中a", want: []string{"中", "a"}},
		{name: "family emoji is one cluster", text: "👨\u200d👩\u200d👧!", want: []string{"👨\u200d👩\u200d👧", "!"}},
		{name: "flag is one cluster", text: "🇦🇸🇺", want: []string{"🇦🇸", "🇺"}},
		{name: "CRLF is one cluster", text: "\r\nx", want: []string{"\r\n", "x"}},
		{name: "invalid byte is one cluster", text: "\xff\xfea", want: []string{"\xff", "\xfe", "a"}},
		{name: "truncated sequence is one byte each", text: "\xe2\x82", want: []string{"\xe2", "\x82"}},
		{name: "invalid byte is not joined to a mark", text: "\xff\u0301", want: []string{"\xff", "\u0301"}},
		{name: "invalid byte after a letter", text: "e\xff", want: []string{"e", "\xff"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for off := 0; off < len(tt.text); {
				end := clusterEnd(tt.text, off)
				got = append(got, tt.text[off:end])
				off = end
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSnapBackAndForwardStayOnBoundaries(t *testing.T) {
	text := "e\u0301x" // boundaries at 0, 3 and 4
	assert.Equal(t, 0, snapBack(text, 1))
	assert.Equal(t, 0, snapBack(text, 0))
	assert.Equal(t, 3, snapBack(text, 3))
	assert.Equal(t, 3, snapForward(text, 1))
	assert.Equal(t, 3, snapForward(text, 3))
	assert.Equal(t, 4, snapBack(text, 9), "past the end is the end")
	assert.Equal(t, 4, snapForward(text, 9))
}

func TestColumnsCountTabsAndWideCharacters(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		tab    int
		off    int
		column int
	}{
		{name: "tab goes to the next stop", text: "a\tb", tab: 4, off: 2, column: 4},
		{name: "tab after a stop is a full tab", text: "abcd\te", tab: 4, off: 5, column: 8},
		{name: "wide character takes two", text: "中a", tab: 4, off: 3, column: 2},
		{name: "combining mark takes none", text: "e\u0301x", tab: 4, off: 3, column: 1},
		{name: "end of text", text: "ab", tab: 8, off: 2, column: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.column, columnAt(tt.text, tt.off, tt.tab))
		})
	}
}

func TestOffsetAtColumnPicksTheFurthestBoundaryNotAfterTheColumn(t *testing.T) {
	tests := []struct {
		name   string
		text   string
		column int
		want   int
	}{
		{name: "exact column", text: "abcd", column: 2, want: 2},
		{name: "past the end gives the end", text: "ab", column: 9, want: 2},
		{name: "inside a tab goes before it", text: "a\tb", column: 2, want: 1},
		{name: "on a tab's start column", text: "a\tb", column: 1, want: 1},
		{name: "inside a wide character goes before it", text: "中a", column: 1, want: 0},
		{name: "wide character's second column is after it", text: "中a", column: 2, want: 3},
		{name: "empty text", text: "", column: 5, want: 0},
		{name: "column zero", text: "ab", column: 0, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, offsetAtColumn(tt.text, tt.column, 4))
		})
	}
}

func TestLineCountAndClampPosition(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		lineCount int
		clamp     Position
		want      Position
	}{
		{name: "no lines has one", content: "", lineCount: 1, clamp: Position{Line: 3, Offset: 3}, want: Position{}},
		{name: "no final newline", content: "a\nb", lineCount: 2, clamp: Position{Line: 1, Offset: 9}, want: Position{Line: 1, Offset: 1}},
		{name: "final newline adds the empty line", content: "a\nb\n", lineCount: 3, clamp: Position{Line: 2, Offset: 4}, want: Position{Line: 2, Offset: 0}},
		{name: "CRLF final newline", content: "a\r\n", lineCount: 2, clamp: Position{Line: 0, Offset: 1}, want: Position{Line: 0, Offset: 1}},
		{name: "negative values go to the start", content: "ab", lineCount: 1, clamp: Position{Line: -2, Offset: -1}, want: Position{}},
		{name: "inside a character goes back to it", content: "e\u0301", lineCount: 1, clamp: Position{Offset: 1}, want: Position{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := SplitLines(tt.content)
			assert.Equal(t, tt.lineCount, LineCount(lines))
			assert.Equal(t, tt.want, ClampPosition(lines, tt.clamp))
		})
	}
}

func TestCellsAroundAPosition(t *testing.T) {
	lines := SplitLines("ab\r\ne\u0301\n")
	// The line break after "ab" is a cell, which comes before the start of the second line.
	before, cell, ok := cellBefore(lines, Position{Line: 1})
	assert.True(t, ok)
	assert.Equal(t, "\n", cell)
	assert.Equal(t, Position{Line: 0, Offset: 2}, before)

	before, cell, ok = cellBefore(lines, Position{Line: 1, Offset: 3})
	assert.True(t, ok)
	assert.Equal(t, "e\u0301", cell)
	assert.Equal(t, Position{Line: 1}, before)

	_, _, ok = cellBefore(lines, Position{})
	assert.False(t, ok, "nothing is before the start")

	after, cell, ok := cellAfter(lines, Position{Line: 0, Offset: 2})
	assert.True(t, ok)
	assert.Equal(t, "\n", cell)
	assert.Equal(t, Position{Line: 1}, after)

	after, cell, ok = cellAfter(lines, Position{Line: 1, Offset: 3})
	assert.True(t, ok)
	assert.Equal(t, "\n", cell)
	assert.Equal(t, Position{Line: 2}, after, "the break after the last line leads to the empty line")

	_, _, ok = cellAfter(lines, Position{Line: 2})
	assert.False(t, ok, "the empty line after the last break is the end of the document")
}

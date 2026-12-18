package blame

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

func TestPreviousLine(t *testing.T) {
	older := filediff.SplitLines("one\ntwo\nthree\n")
	// The newer version adds a line at the top and changes "three".
	newer := filediff.SplitLines("zero\none\ntwo\nthree changed\n")

	line, ok := PreviousLine(older, newer, 1)
	assert.True(t, ok)
	assert.Equal(t, 0, line, "a matching line is the line it matches")

	line, ok = PreviousLine(older, newer, 3)
	assert.True(t, ok)
	assert.Equal(t, 2, line, "the changed line is at its place in the old block, kept within the file")
}

func TestPreviousLineWithNoOldLines(t *testing.T) {
	_, ok := PreviousLine(nil, filediff.SplitLines("a\n"), 0)
	assert.False(t, ok)
}

func TestPreviousIndexIgnoresLineEndings(t *testing.T) {
	// The older version is stored with CRLF endings, as autocrlf keeps it in a checkout; the blamed lines of the
	// newer version have none. The line matched is the second one, whatever the endings are.
	older := "one\r\ntwo\r\nthree\r\n"
	newer := []string{"one", "TWO", "three"}

	index, ok := PreviousIndex(older, newer, 1)
	assert.True(t, ok)
	assert.Equal(t, 1, index)

	index, ok = PreviousIndex(older, newer, 2)
	assert.True(t, ok)
	assert.Equal(t, 2, index)
}

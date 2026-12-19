package filediff

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestPasteKeepsItsIndentAndIsOneStep: a pasted text goes in as it is, so the new line that a paste starts
// gets no indent from the line above, and the whole paste is one change: one undo takes it back.
func TestPasteKeepsItsIndentAndIsOneStep(t *testing.T) {
	e := placed("    foo", at(0, 7))
	assert.True(t, e.Paste("\n  bar\n\tbaz"))
	assert.Equal(t, "    foo\n  bar\n\tbaz", textOf(e))

	assert.True(t, e.Undo())
	assert.Equal(t, "    foo", textOf(e), "one undo takes the whole paste back")
	assert.False(t, e.Undo(), "the paste was the only step")
}

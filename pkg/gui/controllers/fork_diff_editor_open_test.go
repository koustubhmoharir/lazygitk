package controllers

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/jesseduffield/lazygit/pkg/gui/types"
	"github.com/stretchr/testify/assert"
)

// The diff's rows are read from the two sides: the old side's text is "a\nb\nc\n" and the new side's is
// "a\nB\nc\nd\n", so the rows are context a, deleted b, added B, context c, added d.
func openTestSides() (oldLen int, newLen int, blocks []filediff.Block) {
	oldLines := filediff.SplitLines("a\nb\nc\n")
	newLines := filediff.SplitLines("a\nB\nc\nd\n")
	blocks = filediff.LineMatcher{}.Match(oldLines, newLines)
	return len(oldLines), len(newLines), blocks
}

// TestEditorOpensOnTheLineOfEveryRowKindOnEitherSide is the editor's start line for each kind of row the
// diff shows, with each side active. A context row has its new line only, and an added row its new line;
// the old side's line of each is the one that corresponds to it, not line 1.
func TestEditorOpensOnTheLineOfEveryRowKindOnEitherSide(t *testing.T) {
	oldLen, newLen, blocks := openTestSides()
	tests := []struct {
		name     string
		info     types.DiffLineInfo
		active   filediff.Side
		expected int
	}{
		{"context row, new side", types.DiffLineInfo{Type: types.DiffLineContext, OldLine: 0, NewLine: 3}, filediff.SideNew, 2},
		{"context row, old side", types.DiffLineInfo{Type: types.DiffLineContext, OldLine: 0, NewLine: 3}, filediff.SideOld, 2},
		{"context row on line 3 of the old side", types.DiffLineInfo{Type: types.DiffLineContext, OldLine: 0, NewLine: 1}, filediff.SideOld, 0},
		{"added row, new side", types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 2}, filediff.SideNew, 1},
		{"added row, old side", types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 2}, filediff.SideOld, 1},
		{"added row past the old text, old side", types.DiffLineInfo{Type: types.DiffLineAdded, NewLine: 4}, filediff.SideOld, 2},
		{"deleted row, old side", types.DiffLineInfo{Type: types.DiffLineDeleted, OldLine: 2, NewLine: 2}, filediff.SideOld, 1},
		{"deleted row, new side", types.DiffLineInfo{Type: types.DiffLineDeleted, OldLine: 2, NewLine: 2}, filediff.SideNew, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, editorLineOfRow(tt.info, tt.active, blocks, oldLen, newLen))
		})
	}
}

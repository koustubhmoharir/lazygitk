package types

import (
	"testing"

	"github.com/jesseduffield/lazygit/pkg/config"
	"github.com/jesseduffield/lazygit/pkg/gui/filediff"
	"github.com/stretchr/testify/assert"
)

func TestSideBySideForChoosesByWidthInTheAutomaticLayout(t *testing.T) {
	assert.False(t, SideBySideFor(config.DiffLayoutAutomatic, SideBySideMinWidth-1))
	assert.True(t, SideBySideFor(config.DiffLayoutAutomatic, SideBySideMinWidth))
	assert.True(t, SideBySideFor(config.DiffLayoutAutomatic, 400))
}

func TestSideBySideForFollowsAnExplicitLayoutAtAnyWidth(t *testing.T) {
	assert.True(t, SideBySideFor(config.DiffLayoutSideBySide, 40))
	assert.False(t, SideBySideFor(config.DiffLayoutInline, 400))
}

func TestSideBySideForShowsInlineWhenThereIsNoRoomForTwoColumns(t *testing.T) {
	assert.False(t, SideBySideFor(config.DiffLayoutSideBySide, minSideBySideWidth-1))
	assert.True(t, SideBySideFor(config.DiffLayoutSideBySide, minSideBySideWidth))
}

func TestColumnWidthOfSplitsThePaneEvenlyAroundTheBar(t *testing.T) {
	assert.Equal(t, 69, ColumnWidthOf(140), "one column is left over")
	assert.Equal(t, 70, ColumnWidthOf(141))
	assert.Equal(t, 1, ColumnWidthOf(minSideBySideWidth))
}

func TestSideAtColumnTellsTheTwoColumnsApartAndSkipsTheBar(t *testing.T) {
	// A pane 9 columns wide has columns 0-3 and 5-8 of 4 columns each, with the bar at 4.
	side, ok := SideAtColumn(0, 9)
	assert.True(t, ok)
	assert.Equal(t, filediff.SideOld, side)

	side, ok = SideAtColumn(3, 9)
	assert.True(t, ok)
	assert.Equal(t, filediff.SideOld, side)

	_, ok = SideAtColumn(4, 9)
	assert.False(t, ok, "the bar")

	side, ok = SideAtColumn(5, 9)
	assert.True(t, ok)
	assert.Equal(t, filediff.SideNew, side)

	side, ok = SideAtColumn(8, 9)
	assert.True(t, ok)
	assert.Equal(t, filediff.SideNew, side)
}

func TestSplitDiffWrapping(t *testing.T) {
	for _, w := range []int{99, 100, 139, 140} {
		assert.Equal(t, w >= 100, SplitDiff(config.DiffLayoutAutomatic, w, true))
		assert.Equal(t, w >= 140, SplitDiff(config.DiffLayoutAutomatic, w, false))
	}
}

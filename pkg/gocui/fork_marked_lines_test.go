package gocui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/stretchr/testify/assert"
)

// lineBlocksView is a list view, highlighting the cursor's line alone on its second line, with
// a block on columns 2 to 4 of its first two lines.
func lineBlocksView(t *testing.T) *View {
	t.Helper()
	WithSimulationScreen(t, 14, 6)

	v := NewView("name", 0, 0, 11, 5, OutputNormal) // InnerWidth 10
	v.Highlight = true
	v.HighlightCursorOnly = true
	v.SelBgColor = ColorGreen
	v.InactiveViewSelBgColor = ColorBlue
	v.writeString("\x1b[33m0123456789abc\x1b[0m\n\x1b[33m0123456789abc\x1b[0m\n\x1b[33m0123456789abc\x1b[0m\n")
	v.FocusPoint(0, 1, false)
	v.SetLineBlocks([]bool{true, true, false}, ColumnRange{Start: 2, End: 5})
	return v
}

// reversedColumns shows which columns of a row of the view are drawn in reverse video.
func reversedColumns(y int) string {
	var result strings.Builder
	for x := range 10 {
		_, style := viewCell(x, y)
		if style.HasReverse() {
			result.WriteString("#")
		} else {
			result.WriteString(".")
		}
	}
	return result.String()
}

func rowText(y int) string {
	var result strings.Builder
	for x := range 10 {
		chr, _ := viewCell(x, y)
		result.WriteString(chr)
	}
	return result.String()
}

func TestLineBlocksReverseOnlyTheirColumnsOfMarkedLines(t *testing.T) {
	v := lineBlocksView(t)
	yellow := getTcellColor(ColorYellow, OutputNormal)

	for _, focused := range []bool{true, false} {
		v.draw(focused)
		selBg := getTcellColor(ColorGreen, OutputNormal)
		if !focused {
			selBg = getTcellColor(ColorBlue, OutputNormal)
		}

		assert.Equal(t, "..###.....", reversedColumns(0))
		assert.Equal(t, "..###.....", reversedColumns(1), "the cursor's line")
		assert.Equal(t, "..........", reversedColumns(2))

		_, style := viewCell(2, 0)
		assert.Equal(t, yellow, style.GetForeground())
		assert.Equal(t, tcell.ColorDefault, style.GetBackground())
		// Reverse video over these colors shows a block of the text's color.
		_, style = viewCell(2, 1)
		assert.Equal(t, yellow, style.GetForeground())
		assert.Equal(t, selBg, style.GetBackground())
		assert.Equal(t, selBg, viewCellBg(0, 1))
	}
}

func TestLineBlocksOnAnUnmarkedCursorLine(t *testing.T) {
	v := lineBlocksView(t)
	v.SetLineBlocks([]bool{true, false, false}, ColumnRange{Start: 2, End: 5})
	v.draw(true)

	assert.Equal(t, "..###.....", reversedColumns(0))
	assert.Equal(t, "..........", reversedColumns(1))
	assert.Equal(t, getTcellColor(ColorGreen, OutputNormal), viewCellBg(2, 1))
}

func TestLineBlocksDoNotMoveTheContent(t *testing.T) {
	v := lineBlocksView(t)
	v.draw(true)
	marked := []string{rowText(0), rowText(1), rowText(2)}

	v.SetLineBlocks(nil, ColumnRange{})
	v.draw(true)

	assert.Equal(t, marked, []string{rowText(0), rowText(1), rowText(2)})
	assert.Equal(t, "0123456789", rowText(0))
	assert.Equal(t, "..........", reversedColumns(0))
	assert.Equal(t, "..........", reversedColumns(1))
}

func TestLineBlocksFollowTheContentWhenScrolledSideways(t *testing.T) {
	v := lineBlocksView(t)
	v.SetOriginX(3)
	v.draw(true)

	assert.Equal(t, "3456789abc", rowText(0))
	assert.Equal(t, "##........", reversedColumns(0))

	// A frozen column is the content's own column wherever the rest is scrolled to.
	v.FixedColumns = 3
	v.draw(true)
	assert.Equal(t, "0126789abc", rowText(0))
	assert.Equal(t, "..#.......", reversedColumns(0))
}

func TestLineBlocksWithWideCharacters(t *testing.T) {
	WithSimulationScreen(t, 14, 6)
	v := NewView("name", 0, 0, 11, 5, OutputNormal)
	v.writeString("a世界b\n")
	// The second wide character starts at column 3, and the block ends inside it.
	v.SetLineBlocks([]bool{true}, ColumnRange{Start: 3, End: 4})
	v.draw(true)

	_, style := viewCell(3, 0)
	assert.True(t, style.HasReverse())
	_, style = viewCell(1, 0)
	assert.False(t, style.HasReverse())
	_, style = viewCell(5, 0)
	assert.False(t, style.HasReverse())
}

func TestSearchMatchWinsOverALineBlock(t *testing.T) {
	v := lineBlocksView(t)
	v.UpdateSearchResults("23", nil)
	v.draw(true)

	assert.Equal(t, "....#.....", reversedColumns(0))
	_, style := viewCell(2, 0)
	assert.Equal(t, getTcellColor(ColorBlack, OutputNormal), style.GetForeground())
}

func TestLineBlockAccessors(t *testing.T) {
	v := lineBlocksView(t)

	assert.True(t, v.HasLineBlock(0))
	assert.False(t, v.HasLineBlock(2))
	assert.False(t, v.HasLineBlock(3))
	assert.False(t, v.HasLineBlock(-1))
	assert.Equal(t, []string{"0123456789abc", "0123456789abc"}, v.LineBlockTexts())

	v.SetLineBlocks(nil, ColumnRange{})
	assert.False(t, v.HasLineBlock(0))
	assert.Empty(t, v.LineBlockTexts())
}
